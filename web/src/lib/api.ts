export const API_BASE = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080';

export interface User {
  id: string;
  email: string;
  phone?: string;
  role: string;
  status: string;
  created_at: string;
}

export interface Identity {
  id: string;
  eka_id: string;
  user_id: string;
  status: string;
  verification_level: string;
  verified_at?: string;
  created_at: string;
}

export interface Profile {
  identity_id: string;
  legal_name: string;
  date_of_birth: string;
  gender?: string;
  profile_photo_url?: string;
  phone?: string;
  email?: string;
  address_line1?: string;
  city?: string;
  state?: string;
  postal_code?: string;
  country?: string;
}

export interface Credential {
  id: string;
  identity_id: string;
  type: string;
  issuer_name: string;
  status: string;
  issued_at: string;
  expires_at?: string;
  verification_method: string;
  metadata?: Record<string, unknown>;
}

export interface VerificationRequest {
  id: string;
  org_id: string;
  org_name?: string;
  identity_id: string;
  eka_id?: string;
  requested_scopes: string[];
  purpose: string;
  status: string;
  approved_at?: string;
  expires_at: string;
  created_at: string;
}

export interface QRTokenResponse {
  token: string;
  verify_url: string;
  expires_at: string;
  allowed_scopes: string[];
}

export interface QRVerificationResult {
  status: string;
  did?: string;
  eka_id: string;
  verification_level: string;
  verified_at?: string;
  legal_name?: string;
  disclosed_claims: Record<string, unknown>;
  verification_date: string;
  verifiable_presentation?: W3CVerifiablePresentation;
}

export interface IdentityDocument {
  id: string;
  identity_id: string;
  document_type: string;
  document_name: string;
  mime_type: string;
  file_size: number;
  sha256_hash: string;
  file_content?: string;
  status: string;
  created_at: string;
}

export interface AmendmentRequest {
  id: string;
  identity_id: string;
  eka_id?: string;
  requested_changes: Record<string, unknown>;
  current_values?: Record<string, unknown>;
  snapshot_prev_values?: Record<string, unknown>;
  justification: string;
  document_ids: string[];
  documents?: IdentityDocument[];
  status: string;
  reviewed_by?: string;
  reviewed_at?: string;
  rejection_reason?: string;
  created_at: string;
  updated_at: string;
}

export interface DuplicateFlag {
  id: string;
  identity_id: string;
  suspected_duplicate_id: string;
  confidence_score: number;
  match_reasons: string[];
  status: string;
  reviewed_by?: string;
  reviewed_at?: string;
  created_at: string;
  primary_eka_id?: string;
  primary_name?: string;
  primary_photo?: string;
  suspected_eka_id?: string;
  suspected_name?: string;
  suspected_photo?: string;
}

export interface AuditEvent {
  event_id: string;
  actor_id?: string;
  actor_type: string;
  action: string;
  resource_type: string;
  resource_id: string;
  result: string;
  ip_address?: string;
  user_agent?: string;
  request_id?: string;
  metadata?: Record<string, unknown>;
  created_at: string;
}

// --- W3C Verifiable Credentials & DID Types ---

export interface W3CIssuer {
  id: string;
  name?: string;
}

export interface W3CProof {
  type: string;
  created: string;
  verificationMethod: string;
  proofPurpose: string;
  proofValue: string;
}

export interface W3CVerifiableCredential {
  '@context': string[];
  id: string;
  type: string[];
  issuer: W3CIssuer;
  issuanceDate: string;
  expirationDate?: string;
  credentialSubject: {
    id: string;
    claims: Record<string, unknown>;
  };
  proof?: W3CProof;
}

export interface W3CVerifiablePresentation {
  '@context': string[];
  id: string;
  type: string[];
  holder: string;
  verifiableCredential: W3CVerifiableCredential[];
  proof?: W3CProof;
}

export interface DIDVerificationMethod {
  id: string;
  type: string;
  controller: string;
  publicKeyJwk?: Record<string, unknown>;
}

export interface DIDDocument {
  '@context': string[];
  id: string;
  alsoKnownAs?: string[];
  verificationMethod: DIDVerificationMethod[];
  authentication: string[];
  assertionMethod: string[];
  service?: Array<{
    id: string;
    type: string;
    serviceEndpoint: string;
  }>;
}

export interface AuthResponse {
  token: string;
  user: User;
  identity?: Identity;
  profile?: Profile;
}

export interface MyIdentityResponse {
  did: string;
  identity: Identity;
  profile: Profile | null;
  credentials: Credential[];
}

export interface RegistrationPayload {
  email: string;
  phone: string;
  password: string;
  legal_name: string;
  date_of_birth: string;
  gender?: string;
  profile_photo_url?: string;
  country?: string;
  otp_code: string;
  metadata?: Record<string, unknown>;
}

export interface CreateVerificationRequestPayload {
  eka_id: string;
  purpose: string;
  requested_scopes: string[];
  duration_days?: number;
  org_id?: string;
}

// --- Core Fetch Helper ---

async function apiFetch<T>(
  path: string,
  options: {
    method?: string;
    token?: string;
    body?: unknown;
    fallbackError?: string;
  } = {}
): Promise<T> {
  const { method = 'GET', token, body, fallbackError = 'Request failed' } = options;
  const headers: Record<string, string> = {};
  if (body !== undefined) {
    headers['Content-Type'] = 'application/json';
  }
  if (token) {
    headers.Authorization = `Bearer ${token}`;
  }

  const res = await fetch(`${API_BASE}${path}`, {
    method,
    headers,
    body: body !== undefined ? JSON.stringify(body) : undefined,
  });

  if (!res.ok) {
    let message = `${fallbackError} (HTTP ${res.status})`;
    try {
      const errData = await res.json();
      if (errData?.error?.message) {
        message = errData.error.message;
      }
    } catch {
      // Response body was not JSON
    }
    throw new Error(message);
  }

  return res.json() as Promise<T>;
}

// --- API Client Functions ---

export function requestOTP(target: string): Promise<{ message: string; target: string; dev_otp?: string }> {
  return apiFetch('/api/v1/auth/request-otp', {
    method: 'POST',
    body: { target },
    fallbackError: 'Failed to request OTP',
  });
}

export function registerUser(payload: RegistrationPayload): Promise<AuthResponse & { identity: Identity; profile: Profile }> {
  return apiFetch('/api/v1/auth/register', {
    method: 'POST',
    body: payload,
    fallbackError: 'Registration failed',
  });
}

export function loginUser(email: string, password: string): Promise<AuthResponse> {
  return apiFetch('/api/v1/auth/login', {
    method: 'POST',
    body: { email, password },
    fallbackError: 'Login failed',
  });
}

export function getMyIdentity(token: string): Promise<MyIdentityResponse> {
  return apiFetch('/api/v1/identities/me', {
    token,
    fallbackError: 'Failed to fetch identity',
  });
}

export function generateQRToken(token: string, scopes: string[], durationMinutes: number): Promise<QRTokenResponse> {
  return apiFetch('/api/v1/qr/generate', {
    method: 'POST',
    token,
    body: { scopes, duration_minutes: durationMinutes },
    fallbackError: 'Failed to generate QR',
  });
}

export function verifyQRToken(qrToken: string): Promise<QRVerificationResult> {
  return apiFetch('/api/v1/qr/verify', {
    method: 'POST',
    body: { token: qrToken },
    fallbackError: 'Verification failed',
  });
}

export function getPendingVerificationRequests(token: string): Promise<VerificationRequest[]> {
  return apiFetch('/api/v1/verification-requests/pending', {
    token,
    fallbackError: 'Failed to fetch pending requests',
  });
}

export function respondVerificationRequest(token: string, requestId: string, approved: boolean): Promise<{ status: string; approved: boolean }> {
  return apiFetch(`/api/v1/verification-requests/${requestId}/respond`, {
    method: 'POST',
    token,
    body: { approved },
    fallbackError: 'Failed to process consent response',
  });
}

export function createVerificationRequest(token: string, payload: CreateVerificationRequestPayload): Promise<VerificationRequest> {
  return apiFetch('/api/v1/verification-requests', {
    method: 'POST',
    token,
    body: payload,
    fallbackError: 'Failed to submit verification request',
  });
}

// --- W3C Verifiable Credentials & DID APIs ---

export function getDIDDocument(didURI: string): Promise<DIDDocument> {
  return apiFetch(`/api/v1/did/${encodeURIComponent(didURI)}`, {
    fallbackError: 'Failed to resolve DID Document',
  });
}

export function getCredentialW3C(credentialId: string): Promise<W3CVerifiableCredential> {
  return apiFetch(`/api/v1/credentials/${credentialId}/w3c`, {
    fallbackError: 'Failed to export W3C Verifiable Credential',
  });
}

export function verifyW3CCredential(credentialPayload: W3CVerifiableCredential): Promise<{ valid: boolean; status: string; reason?: string }> {
  return apiFetch('/api/v1/credentials/verify-w3c', {
    method: 'POST',
    body: credentialPayload,
    fallbackError: 'W3C Credential verification failed',
  });
}

// --- Admin APIs ---

export function adminListIdentities(token: string): Promise<{ identities: Identity[]; total: number }> {
  return apiFetch('/api/v1/admin/identities?limit=50', {
    token,
    fallbackError: 'Failed to load identities',
  });
}

export function adminUpdateStatus(token: string, identityId: string, status: string): Promise<{ message: string }> {
  return apiFetch(`/api/v1/admin/identities/${identityId}/status`, {
    method: 'POST',
    token,
    body: { status },
    fallbackError: 'Failed to update status',
  });
}

export function adminListDuplicates(token: string): Promise<DuplicateFlag[]> {
  return apiFetch('/api/v1/admin/duplicates', {
    token,
    fallbackError: 'Failed to load duplicate queue',
  });
}

export function adminResolveDuplicate(token: string, flagId: string, status: string): Promise<{ message: string }> {
  return apiFetch(`/api/v1/admin/duplicates/${flagId}/resolve`, {
    method: 'POST',
    token,
    body: { status },
    fallbackError: 'Failed to resolve duplicate flag',
  });
}

export function adminListAudit(token: string): Promise<{ events: AuditEvent[]; total: number }> {
  return apiFetch('/api/v1/admin/audit?limit=50', {
    token,
    fallbackError: 'Failed to load audit events',
  });
}

// --- Supporting Documents & Profile Amendment APIs ---

export function uploadIdentityDocument(
  token: string,
  payload: {
    document_type: string;
    document_name: string;
    mime_type: string;
    file_content: string;
  }
): Promise<IdentityDocument> {
  return apiFetch('/api/v1/identities/me/documents', {
    method: 'POST',
    token,
    body: payload,
    fallbackError: 'Failed to upload document',
  });
}

export function listMyDocuments(token: string): Promise<IdentityDocument[]> {
  return apiFetch('/api/v1/identities/me/documents', {
    token,
    fallbackError: 'Failed to load documents',
  });
}

export function createAmendmentRequest(
  token: string,
  payload: {
    requested_changes: Record<string, string>;
    justification: string;
    document_ids: string[];
  }
): Promise<AmendmentRequest> {
  return apiFetch('/api/v1/identities/me/amendments', {
    method: 'POST',
    token,
    body: payload,
    fallbackError: 'Failed to submit amendment request',
  });
}

export function listMyAmendments(token: string): Promise<AmendmentRequest[]> {
  return apiFetch('/api/v1/identities/me/amendments', {
    token,
    fallbackError: 'Failed to load amendment requests',
  });
}

export function adminListAmendments(token: string): Promise<{ amendments: AmendmentRequest[]; total: number }> {
  return apiFetch('/api/v1/admin/amendments?limit=50', {
    token,
    fallbackError: 'Failed to load amendment queue',
  });
}

export function adminReviewAmendment(
  token: string,
  requestId: string,
  approved: boolean,
  rejectionReason = ''
): Promise<{ message: string; amendment: AmendmentRequest }> {
  return apiFetch(`/api/v1/admin/amendments/${requestId}/review`, {
    method: 'POST',
    token,
    body: { approved, rejection_reason: rejectionReason },
    fallbackError: 'Failed to review amendment',
  });
}
