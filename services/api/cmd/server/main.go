package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
	_ "github.com/lib/pq"
	"github.com/sauryah/eka-id/services/api/internal/config"
	"github.com/sauryah/eka-id/services/api/internal/domain"
	"github.com/sauryah/eka-id/services/api/internal/handler"
	"github.com/sauryah/eka-id/services/api/internal/middleware"
	"github.com/sauryah/eka-id/services/api/internal/repository"
	"github.com/sauryah/eka-id/services/api/internal/search"
	"github.com/sauryah/eka-id/services/api/internal/service"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	cfg := config.Load()
	if err := cfg.Validate(); err != nil {
		if cfg.IsProduction() {
			log.Fatalf("[FATAL] Invalid production configuration: %v", err)
		}
		log.Printf("[WARN] Configuration warning: %v", err)
	}
	log.Printf("[INFO] Starting EKA ID Core API server in %s mode...", cfg.Environment)

	var (
		userRepo  repository.UserRepository
		identRepo repository.IdentityRepository
		profRepo  repository.ProfileRepository
		orgRepo   repository.OrganizationRepository
		verifRepo repository.VerificationRepository
		qrRepo    repository.QRRepository
		credRepo  repository.CredentialRepository
		auditRepo repository.AuditRepository
		dedupRepo repository.DuplicateRepository
		docRepo   repository.DocumentRepository
		amendRepo repository.AmendmentRepository
	)

	var dbChecker handler.ReadinessChecker
	var sqlDB *sql.DB

	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBSSLMode,
	)
	db, err := sql.Open("postgres", dsn)
	var dbConnected bool
	var lastPingErr error
	if err == nil {
		db.SetMaxOpenConns(25)
		db.SetMaxIdleConns(5)
		db.SetConnMaxLifetime(5 * time.Minute)
		db.SetConnMaxIdleTime(2 * time.Minute)

		for attempt := 1; attempt <= 5; attempt++ {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			if pingErr := db.PingContext(ctx); pingErr == nil {
				dbConnected = true
				log.Printf("[INFO] Connected to PostgreSQL on %s:%s (attempt %d/5)", cfg.DBHost, cfg.DBPort, attempt)
				cancel()
				break
			} else {
				lastPingErr = pingErr
				if attempt < 5 {
					log.Printf("[INFO] Waiting for PostgreSQL at %s:%s (attempt %d/5: %v)...", cfg.DBHost, cfg.DBPort, attempt, pingErr)
					time.Sleep(1500 * time.Millisecond)
				}
			}
			cancel()
		}
		if !dbConnected {
			_ = db.Close()
		}
	} else {
		lastPingErr = err
	}

	if dbConnected {
		sqlDB = db
		pgStore := repository.NewPostgresStore(db)
		if migErr := pgStore.AutoMigrate(context.Background()); migErr != nil {
			log.Printf("[WARN] AutoMigrate warning: %v", migErr)
		} else {
			log.Printf("[INFO] PostgreSQL schema auto-migrated successfully.")
		}
		dbChecker = pgStore
		userRepo = pgStore.Users
		identRepo = pgStore.Identities
		profRepo = pgStore.Profiles
		orgRepo = pgStore.Organizations
		verifRepo = pgStore.Verification
		qrRepo = pgStore.QR
		credRepo = pgStore.Credentials
		auditRepo = pgStore.Audit
		dedupRepo = pgStore.Duplicates
		docRepo = pgStore.Documents
		amendRepo = pgStore.Amendments
	} else {
		log.Printf("[WARN] PostgreSQL not available (%v). Initializing resilient disk-backed database...", lastPingErr)
		memStore := repository.NewMemoryStore()
		dataPath := cfg.DataPath
		loaded, loadErr := memStore.LoadFromFile(dataPath)
		if loadErr != nil {
			log.Printf("[WARN] Failed to load data from %s: %v. Re-initializing...", dataPath, loadErr)
		}
		if !loaded {
			log.Printf("[INFO] No existing database file found at %s. Seeding initial demo identities...", dataPath)
			seedMemoryStore(memStore)
		} else {
			log.Printf("[INFO] Successfully loaded permanent database from %s", dataPath)
		}
		memStore.SetPersistenceFile(dataPath)
		_ = memStore.SaveToFile()

		userRepo = memStore.Users
		identRepo = memStore.Identities
		profRepo = memStore.Profiles
		orgRepo = memStore.Organizations
		verifRepo = memStore.Verification
		qrRepo = memStore.QR
		credRepo = memStore.Credentials
		auditRepo = memStore.Audit
		dedupRepo = memStore.Duplicates
		docRepo = memStore.Documents
		amendRepo = memStore.Amendments
	}

	// Service Layer
	auditSvc := service.NewAuditService(auditRepo)
	identSvc := service.NewIdentityService(identRepo, profRepo, auditSvc)
	dedupSvc := service.NewDeduplicationService(profRepo, dedupRepo, identRepo, auditSvc)
	authSvc := service.NewAuthService(userRepo, identSvc, profRepo, dedupSvc, auditSvc, cfg.JWTSecret)
	authSvc.SetJWTExpiration(cfg.JWTExpirationHours)
	if !cfg.IsProduction() && cfg.MockOTPCode != "" {
		authSvc.SetDevMockOTP(true, cfg.MockOTPCode)
	}
	qrSvc := service.NewQRService(qrRepo, identRepo, profRepo, auditSvc, cfg.VerifyURLPrefix)
	verifSvc := service.NewVerificationService(verifRepo, identRepo, profRepo, auditSvc)
	verifSvc.SetOrgRepository(orgRepo)
	vcSvc := service.NewVCService(identRepo, profRepo, orgRepo, credRepo, auditSvc, cfg.JWTSecret, cfg.VerifyURLPrefix)
	amendSvc := service.NewAmendmentService(docRepo, amendRepo, identRepo, profRepo, auditSvc, vcSvc)

	// Rate Limiter Setup (Hybrid: Redis with In-Memory fallback)
	rateLimiter := middleware.NewHybridRateLimiterWithConfig(cfg.RedisHost, cfg.RedisPort, cfg.RedisPassword, cfg.RedisDB, cfg.TrustedProxies)
	if err := rateLimiter.Ping(context.Background()); err != nil {
		log.Printf("[INFO] Redis not available (%v) — using resilient in-memory sliding-window rate limiter", err)
	} else {
		log.Printf("[INFO] Connected to Redis on %s:%s for distributed rate limiting", cfg.RedisHost, cfg.RedisPort)
	}

	// Handler Layer
	h := handler.NewHandlers(authSvc, identSvc, qrSvc, verifSvc, dedupSvc, auditSvc, vcSvc, amendSvc, profRepo, credRepo)
	h.SetTrustedProxies(cfg.TrustedProxies)
	h.SetReadinessCheckers(dbChecker, rateLimiter)

	// Search Engine Setup (Meilisearch with automatic graceful SQL/Memory fallback)
	meiliClient := search.NewMeiliClient(cfg.MeiliHost, cfg.MeiliPort, cfg.MeiliMasterKey)
	if err := meiliClient.Ping(context.Background()); err != nil {
		log.Printf("[INFO] Meilisearch not available (%v) — using database/in-memory search fallback", err)
	} else {
		log.Printf("[INFO] Connected to Meilisearch on %s:%s", cfg.MeiliHost, cfg.MeiliPort)
		if idxErr := meiliClient.EnsureIndexes(context.Background()); idxErr != nil {
			log.Printf("[WARN] Meilisearch index init warning: %v", idxErr)
		} else {
			syncIdentitiesToSearch(context.Background(), meiliClient, identRepo, profRepo)
		}
	}
	h.SetSearchClient(meiliClient)

	r := buildRouter(h, authSvc, rateLimiter, cfg.CorsAllowedOrigins)

	serverAddr := fmt.Sprintf("%s:%s", cfg.ServerHost, cfg.ServerPort)
	srv := &http.Server{
		Addr:              serverAddr,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	stopChan := make(chan os.Signal, 1)
	signal.Notify(stopChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		log.Printf("[INFO] EKA ID Platform API listening at http://%s", serverAddr)
		log.Printf("[INFO] Interactive OpenAPI Docs available at http://%s/api/v1/docs", serverAddr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("[FATAL] Server terminated: %v", err)
		}
	}()

	<-stopChan
	log.Printf("[INFO] Shutting down EKA ID Platform API server gracefully...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("[ERROR] Server forced to shutdown: %v", err)
	} else {
		log.Printf("[INFO] Server exited cleanly.")
	}

	rateLimiter.Close()
	if sqlDB != nil {
		_ = sqlDB.Close()
	}
}

func buildRouter(
	h *handler.Handlers,
	authSvc *service.AuthService,
	rateLimiter middleware.RateLimiter,
	corsAllowedOrigins string,
) http.Handler {
	r := chi.NewRouter()
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(middleware.SecurityHeaders)
	r.Use(middleware.CORS(corsAllowedOrigins))

	// Global general rate limit (100 req/min)
	r.Use(rateLimiter.Limit(100, time.Minute))

	// Health & System
	r.Get("/health", h.Health)
	r.Get("/ready", h.Ready)
	r.Get("/api/v1/docs", serveOpenAPIDocs)
	r.Get("/api/v1/openapi.yaml", func(w http.ResponseWriter, r *http.Request) {
		candidates := []string{
			"docs/openapi.yaml",
			"../../docs/openapi.yaml",
			"../docs/openapi.yaml",
			"/app/docs/openapi.yaml",
		}
		for _, path := range candidates {
			if data, err := os.ReadFile(path); err == nil {
				w.Header().Set("Content-Type", "application/yaml")
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write(data)
				return
			}
		}
		http.Error(w, "OpenAPI specification file not found", http.StatusNotFound)
	})

	// Public API v1
	r.Route("/api/v1", func(r chi.Router) {
		// Auth (Stricter rate limiting: 15 req/min)
		r.Group(func(r chi.Router) {
			r.Use(rateLimiter.Limit(15, time.Minute))
			r.Post("/auth/request-otp", h.RequestOTP)
			r.Post("/auth/register", h.Register)
			r.Post("/auth/login", h.Login)
		})

		// Public Verification & Identity Lookup (60 req/min)
		r.Group(func(r chi.Router) {
			r.Use(rateLimiter.Limit(60, time.Minute))
			r.Get("/identities/{ekaId}", h.GetPublicIdentity)
			r.Post("/qr/verify", h.VerifyQR)
		})

		// W3C Verifiable Credentials & DID Standards
		r.Get("/did/{did}", h.GetDIDDocument)
		r.Get("/credentials/{id}/w3c", h.GetCredentialW3C)
		r.Post("/credentials/verify-w3c", h.VerifyW3CCredential)

		// Authenticated User Endpoints
		r.Group(func(r chi.Router) {
			r.Use(middleware.AuthMiddleware(authSvc))

			r.Get("/identities/me", h.GetMyIdentity)
			r.Post("/qr/generate", h.GenerateQR)
			r.Get("/verification-requests/pending", h.ListPendingVerificationRequests)
			r.Post("/verification-requests/{id}/respond", h.RespondVerificationRequest)
			r.Get("/events/stream", h.EventsStream)

			// Supporting Document & Identity Amendment Endpoints
			r.Post("/identities/me/documents", h.UploadDocument)
			r.Get("/identities/me/documents", h.ListMyDocuments)
			r.Post("/identities/me/amendments", h.CreateAmendmentRequest)
			r.Get("/identities/me/amendments", h.ListMyAmendments)
		})

		// Organization / Verifier Endpoints (RBAC enforced)
		r.Group(func(r chi.Router) {
			r.Use(middleware.AuthMiddleware(authSvc))
			r.Use(middleware.RequireRole(domain.RoleOrgAdmin, domain.RoleOrgMember, domain.RoleSystemAdmin))

			r.Post("/verification-requests", h.CreateVerificationRequest)
		})

		// Admin Privileged Endpoints
		r.Group(func(r chi.Router) {
			r.Use(middleware.AuthMiddleware(authSvc))
			r.Use(middleware.RequireRole(domain.RoleSystemAdmin))

			r.Get("/admin/identities", h.AdminListIdentities)
			r.Post("/admin/identities/{id}/status", h.AdminUpdateIdentityStatus)
			r.Get("/admin/duplicates", h.AdminListDuplicates)
			r.Post("/admin/duplicates/{id}/resolve", h.AdminResolveDuplicate)
			r.Get("/admin/audit", h.AdminListAudit)

			// Admin Identity Amendment Review Queue
			r.Get("/admin/amendments", h.AdminListAmendments)
			r.Post("/admin/amendments/{id}/review", h.AdminReviewAmendment)
		})
	})

	return r
}

func seedMemoryStore(m *repository.MemoryStore) {
	ctx := context.Background()
	hash, _ := bcrypt.GenerateFromPassword([]byte("Password123!"), bcrypt.DefaultCost)
	now := time.Now().UTC()

	// Admin
	adminID := uuid.MustParse("a0000000-0000-0000-0000-000000000001")
	_ = m.Users.Create(ctx, &domain.User{
		ID:           adminID,
		Email:        "admin@eka.dev",
		PasswordHash: string(hash),
		Role:         domain.RoleSystemAdmin,
		Status:       domain.IdentityStatusActive,
		CreatedAt:    now,
		UpdatedAt:    now,
	})

	// John Mathew
	johnUserID := uuid.MustParse("b0000000-0000-0000-0000-000000000002")
	_ = m.Users.Create(ctx, &domain.User{
		ID:           johnUserID,
		Email:        "john.mathew@example.com",
		Phone:        "+919876500001",
		PasswordHash: string(hash),
		Role:         domain.RoleUser,
		Status:       domain.IdentityStatusActive,
		CreatedAt:    now,
		UpdatedAt:    now,
	})

	johnIdentID := uuid.MustParse("c0000000-0000-0000-0000-000000000003")
	verifiedAt := now.Add(-240 * time.Hour)
	_ = m.Identities.Create(ctx, &domain.Identity{
		ID:                johnIdentID,
		EkaID:             "EKA-7K4M-92PX",
		UserID:            johnUserID,
		Status:            domain.IdentityStatusActive,
		VerificationLevel: domain.VerificationTier1Basic,
		VerifiedAt:        &verifiedAt,
		CreatedAt:         verifiedAt,
		UpdatedAt:         now,
	})

	_ = m.Profiles.Create(ctx, &domain.Profile{
		IdentityID:      johnIdentID,
		LegalName:       "John Mathew",
		DateOfBirth:     "1992-05-14",
		Gender:          "MALE",
		ProfilePhotoURL: "/avatars/john.svg",
		Phone:           "+919876500001",
		Email:           "john.mathew@example.com",
		AddressLine1:    "42 Innovation Park, Koramangala",
		City:            "Bengaluru",
		State:           "Karnataka",
		PostalCode:      "560034",
		Country:         "India",
		Metadata: map[string]interface{}{
			"face_embedding": []float64{
				0.15, -0.08, 0.42, -0.19, 0.22, 0.35, -0.11, 0.05, 0.28, -0.14, 0.31, -0.03,
				0.17, -0.25, 0.08, 0.19, -0.13, 0.06, 0.34, -0.18, 0.23, -0.09, 0.17, -0.22,
				0.12, 0.07, -0.19, 0.31, -0.16, 0.27, -0.04, 0.14,
			},
		},
		CreatedAt: verifiedAt,
		UpdatedAt: now,
	})

	// Org Admin (Sarah Recruiter at Acme Technologies Ltd.)
	orgAdminID := uuid.MustParse("e0000000-0000-0000-0000-000000000005")
	_ = m.Users.Create(ctx, &domain.User{
		ID:           orgAdminID,
		Email:        "sarah.recruiter@acme.example.com",
		Phone:        "+919876599999",
		PasswordHash: string(hash),
		Role:         domain.RoleOrgAdmin,
		Status:       domain.IdentityStatusActive,
		CreatedAt:    now,
		UpdatedAt:    now,
	})

	// Sample Credential
	_ = m.Credentials.Create(ctx, &domain.Credential{
		ID:                 uuid.MustParse("a1111111-1111-1111-1111-111111111111"),
		IdentityID:         johnIdentID,
		Type:               "EMPLOYMENT",
		IssuerName:         "Acme Technologies Ltd.",
		Status:             "ACTIVE",
		IssuedAt:           now.Add(-365 * 24 * time.Hour),
		VerificationMethod: "CORPORATE_DIGITAL_SIGNATURE",
		Metadata: map[string]interface{}{
			"title":      "Senior Systems Architect",
			"department": "Platform Engineering",
		},
		CreatedAt: now,
	})

	// Sample Pending Verification Request from Org
	orgID := uuid.MustParse("d0000000-0000-0000-0000-000000000004")
	_ = m.Organizations.Create(ctx, &domain.Organization{
		ID:         orgID,
		Name:       "Acme Technologies Ltd.",
		Slug:       "acme-tech",
		ApiKeyHash: string(hash),
		Status:     "ACTIVE",
		CreatedAt:  now,
		UpdatedAt:  now,
	})

	_ = m.Verification.CreateRequest(ctx, &domain.VerificationRequest{
		ID:              uuid.MustParse("b2222222-2222-2222-2222-222222222222"),
		OrgID:           orgID,
		OrgName:         "Acme Technologies Ltd.",
		IdentityID:      johnIdentID,
		EkaID:           "EKA-7K4M-92PX",
		RequestedScopes: []string{"identity_valid", "name_match", "phone"},
		Purpose:         "Senior Technical Role Background Onboarding",
		Status:          domain.RequestStatusPending,
		ExpiresAt:       now.Add(7 * 24 * time.Hour),
		CreatedAt:       now,
	})

	// Initial Audit Events
	_ = m.Audit.Record(ctx, &domain.AuditEvent{
		EventID:      uuid.New(),
		ActorID:      &johnUserID,
		ActorType:    "USER",
		Action:       "IDENTITY_CREATED",
		ResourceType: "IDENTITY",
		ResourceID:   "EKA-7K4M-92PX",
		Result:       "SUCCESS",
		IPAddress:    "127.0.0.1",
		RequestID:    "init-seed-01",
		Metadata:     map[string]interface{}{"eka_id": "EKA-7K4M-92PX"},
		CreatedAt:    verifiedAt,
	})
}

func syncIdentitiesToSearch(
	ctx context.Context,
	client *search.MeiliClient,
	identRepo repository.IdentityRepository,
	profRepo repository.ProfileRepository,
) {
	idents, _, err := identRepo.List(ctx, 100, 0)
	if err != nil || len(idents) == 0 {
		return
	}
	docs := make([]search.IdentityDocument, 0, len(idents))
	for _, ident := range idents {
		doc := search.IdentityDocument{
			ID:                ident.ID.String(),
			EkaID:             ident.EkaID,
			UserID:            ident.UserID.String(),
			Status:            ident.Status,
			VerificationLevel: ident.VerificationLevel,
			CreatedAt:         ident.CreatedAt.UTC().Format(time.RFC3339),
		}
		if prof, err := profRepo.GetByIdentityID(ctx, ident.ID); err == nil && prof != nil {
			doc.LegalName = prof.LegalName
			doc.Email = prof.Email
		}
		docs = append(docs, doc)
	}
	if err := client.IndexIdentities(ctx, docs); err != nil {
		log.Printf("[WARN] Failed initial Meilisearch sync: %v", err)
	}
}

func serveOpenAPIDocs(w http.ResponseWriter, r *http.Request) {
	html := `<!DOCTYPE html>
<html lang="en">
<head>
  <title>EKA ID Platform — OpenAPI Documentation</title>
  <meta charset="utf-8"/>
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <style>
    * { box-sizing: border-box; }
    body { margin: 0; font-family: system-ui, -apple-system, sans-serif; background: #f8fafc; color: #0f172a; }
    header { background: #0f172a; color: #fff; padding: 20px 32px; border-bottom: 3px solid #0f766e; }
    header h1 { margin: 0; font-size: 20px; }
    header p { margin: 6px 0 0; font-size: 13px; color: #94a3b8; }
    main { max-width: 1000px; margin: 24px auto; padding: 0 20px; }
    .toolbar { display: flex; gap: 12px; margin-bottom: 16px; align-items: center; }
    .btn { background: #0f766e; color: #fff; border: none; padding: 8px 14px; border-radius: 6px; font-size: 13px; font-weight: 600; text-decoration: none; cursor: pointer; }
    .card { background: #fff; border: 1px solid #e2e8f0; border-radius: 10px; padding: 16px; margin-bottom: 12px; }
    .ep { display: flex; align-items: center; gap: 10px; font-family: ui-monospace, monospace; font-size: 13px; }
    .method { padding: 3px 8px; border-radius: 4px; font-weight: 700; font-size: 11px; color: #fff; }
    .GET { background: #0284c7; } .POST { background: #0f766e; }
    .summary { margin: 6px 0 0; font-size: 13px; color: #475569; }
    pre { background: #0f172a; color: #5eead4; padding: 16px; border-radius: 10px; overflow: auto; font-size: 12px; line-height: 1.5; }
  </style>
</head>
<body>
  <header>
    <h1>EKA ID Platform — Self-Hosted OpenAPI 3.0 Reference</h1>
    <p>100% self-contained documentation served locally with zero external CDN dependencies.</p>
  </header>
  <main>
    <div class="toolbar">
      <a class="btn" href="/api/v1/openapi.yaml" target="_blank">Download openapi.yaml</a>
      <a class="btn" style="background:#334155" href="/health" target="_blank">Check /health</a>
      <a class="btn" style="background:#334155" href="/ready" target="_blank">Check /ready</a>
    </div>
    <div id="endpoints"></div>
    <h3>Raw OpenAPI 3.0 Specification</h3>
    <pre id="spec">Loading /api/v1/openapi.yaml...</pre>
  </main>
  <script>
    fetch('/api/v1/openapi.yaml').then(r => r.text()).then(yaml => {
      document.getElementById('spec').textContent = yaml;
      const lines = yaml.split('\n');
      const container = document.getElementById('endpoints');
      let currentPath = '';
      let currentMethod = '';
      for (const line of lines) {
        const pathMatch = line.match(/^  (\/[^:]+):\s*$/);
        if (pathMatch) { currentPath = pathMatch[1]; continue; }
        const methodMatch = line.match(/^    (get|post|put|patch|delete):\s*$/i);
        if (methodMatch) { currentMethod = methodMatch[1].toUpperCase(); continue; }
        const sumMatch = line.match(/^      summary:\s*(.+)$/);
        if (sumMatch && currentPath && currentMethod) {
          const card = document.createElement('div');
          card.className = 'card';
          card.innerHTML = '<div class="ep"><span class="method ' + currentMethod + '">' + currentMethod + '</span><strong>/api/v1' + currentPath + '</strong></div><p class="summary">' + sumMatch[1].replace(/</g, '&lt;') + '</p>';
          container.appendChild(card);
        }
      }
    }).catch(err => {
      document.getElementById('spec').textContent = 'Failed to load spec: ' + err;
    });
  </script>
</body>
</html>`
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(html))
}
