'use client';

import React, { useEffect, useState, useCallback } from 'react';
import {
  Shield, QrCode, CheckCircle2, Award, Eye, AlertCircle, UserCheck,
  RefreshCw, Key, FileCode, Radio, Zap, FileText
} from 'lucide-react';
import { useRouter } from 'next/navigation';
import { useAuth } from '@/context/AuthContext';
import DigitalEkaCard from '@/components/DigitalEkaCard';
import IdentityOverviewTab from '@/components/dashboard/IdentityOverviewTab';
import QRStudioTab from '@/components/dashboard/QRStudioTab';
import ConsentRequestsTab from '@/components/dashboard/ConsentRequestsTab';
import CredentialsTab from '@/components/dashboard/CredentialsTab';
import AmendmentsTab from '@/components/dashboard/AmendmentsTab';
import PrivacyTab from '@/components/dashboard/PrivacyTab';
import JsonInspectorModal from '@/components/dashboard/JsonInspectorModal';
import AmendmentRequestModal, { AmendmentFormState } from '@/components/dashboard/AmendmentRequestModal';
import {
  API_BASE,
  getMyIdentity, generateQRToken, getPendingVerificationRequests,
  respondVerificationRequest, getCredentialW3C, getDIDDocument,
  uploadIdentityDocument, listMyDocuments, createAmendmentRequest, listMyAmendments,
  Identity, Profile, Credential, VerificationRequest, W3CVerifiableCredential, DIDDocument,
  IdentityDocument, AmendmentRequest, QRTokenResponse
} from '@/lib/api';

const MAX_UPLOAD_BYTES = 10 * 1024 * 1024;

export default function DashboardPage() {
  const { token, isLoading: authLoading, logout } = useAuth();
  const router = useRouter();
  const [activeTab, setActiveTab] = useState<'identity' | 'card' | 'qr' | 'requests' | 'credentials' | 'amendments' | 'privacy'>('identity');
  const [loading, setLoading] = useState(true);
  const [identity, setIdentity] = useState<Identity | null>(null);
  const [profile, setProfile] = useState<Profile | null>(null);
  const [credentials, setCredentials] = useState<Credential[]>([]);
  const [requests, setRequests] = useState<VerificationRequest[]>([]);
  const [documents, setDocuments] = useState<IdentityDocument[]>([]);
  const [amendments, setAmendments] = useState<AmendmentRequest[]>([]);
  const [error, setError] = useState<string | null>(null);

  const [sseConnected, setSseConnected] = useState(false);
  const [liveEventMessage, setLiveEventMessage] = useState<string | null>(null);

  const [qrDuration, setQrDuration] = useState<number>(15);
  const [qrScopes, setQrScopes] = useState<string[]>(['identity_valid', 'legal_name']);
  const [generatedQR, setGeneratedQR] = useState<QRTokenResponse | null>(null);
  const [qrGenerating, setQrGenerating] = useState(false);

  const [actionSuccess, setActionSuccess] = useState<string | null>(null);

  const [selectedVC, setSelectedVC] = useState<W3CVerifiableCredential | null>(null);
  const [loadingVC, setLoadingVC] = useState(false);
  const [didDoc, setDidDoc] = useState<DIDDocument | null>(null);
  const [loadingDID, setLoadingDID] = useState(false);

  const [showAmendmentModal, setShowAmendmentModal] = useState(false);
  const [amendForm, setAmendForm] = useState<AmendmentFormState>({
    legal_name: '',
    date_of_birth: '',
    gender: 'MALE',
    address_line1: '',
    city: '',
    state: '',
    postal_code: '',
    justification: '',
  });
  const [submittingAmendment, setSubmittingAmendment] = useState(false);
  const [uploadingDoc, setUploadingDoc] = useState(false);
  const [docType, setDocType] = useState('PASSPORT');
  const [selectedDocIDs, setSelectedDocIDs] = useState<string[]>([]);

  const loadDashboardData = useCallback(async () => {
    if (!token) {
      router.push('/login');
      return;
    }

    try {
      setLoading(true);
      setError(null);
      const data = await getMyIdentity(token);
      setIdentity(data.identity);
      setProfile(data.profile);
      setCredentials(data.credentials || []);

      if (data.profile) {
        setAmendForm({
          legal_name: data.profile.legal_name || '',
          date_of_birth: data.profile.date_of_birth || '',
          gender: data.profile.gender || 'MALE',
          address_line1: data.profile.address_line1 || '',
          city: data.profile.city || '',
          state: data.profile.state || '',
          postal_code: data.profile.postal_code || '',
          justification: '',
        });
      }

      const [reqRes, amendRes, docRes, qrRes] = await Promise.allSettled([
        getPendingVerificationRequests(token),
        listMyAmendments(token),
        listMyDocuments(token),
        generateQRToken(token, ['identity_valid', 'legal_name'], 15),
      ]);

      if (reqRes.status === 'fulfilled') setRequests(reqRes.value || []);
      if (amendRes.status === 'fulfilled') setAmendments(amendRes.value || []);
      if (docRes.status === 'fulfilled') setDocuments(docRes.value || []);
      if (qrRes.status === 'fulfilled') setGeneratedQR(qrRes.value);
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : 'Failed to load identity dashboard.');
    } finally {
      setLoading(false);
    }
  }, [token, router]);

  useEffect(() => {
    if (authLoading) return;
    if (!token) {
      router.push('/login');
      return;
    }

    loadDashboardData();

    let eventSource: EventSource | null = null;
    try {
      eventSource = new EventSource(`${API_BASE}/api/v1/events/stream?token=${encodeURIComponent(token)}`);
      eventSource.onopen = () => setSseConnected(true);
      eventSource.addEventListener('CONNECTED', () => setSseConnected(true));

      eventSource.addEventListener('CONSENT_REQUEST_CREATED', async (e: MessageEvent) => {
        try {
          const data = JSON.parse(e.data);
          const org = data.payload?.org_name || 'An organization';
          setLiveEventMessage(`Real-Time Alert: ${org} has sent an identity verification request!`);
          const updated = await getPendingVerificationRequests(token);
          setRequests(updated || []);
        } catch (err) {
          console.error('SSE message parse error:', err);
        }
      });

      eventSource.addEventListener('AMENDMENT_STATUS_CHANGED', async (e: MessageEvent) => {
        try {
          const data = JSON.parse(e.data);
          if (data.payload?.status === 'APPROVED') {
            setActionSuccess('Profile amendment APPROVED! Your verified identity profile is updated.');
          } else {
            setError(`Amendment request was ${data.payload?.status}: ${data.payload?.rejection_reason || 'See details'}`);
          }
          await loadDashboardData();
        } catch (err) {
          console.error('SSE amendment event error:', err);
        }
      });

      eventSource.onerror = () => setSseConnected(false);
    } catch (err) {
      console.warn('SSE subscription failed:', err);
    }

    return () => {
      if (eventSource) eventSource.close();
    };
  }, [authLoading, token, router, loadDashboardData]);

  const handleGenerateCustomQR = async () => {
    if (!token) return;
    setQrGenerating(true);
    try {
      const qr = await generateQRToken(token, qrScopes, qrDuration);
      setGeneratedQR(qr);
      setActionSuccess('Fresh verification QR code generated!');
      setTimeout(() => setActionSuccess(null), 4000);
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : 'Failed to generate QR');
    } finally {
      setQrGenerating(false);
    }
  };

  const handleToggleDocSelection = (docId: string) => {
    setSelectedDocIDs((prev) =>
      prev.includes(docId) ? prev.filter((id) => id !== docId) : [...prev, docId]
    );
  };

  const handleFileUpload = async (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (!file || !token) return;

    if (file.size > MAX_UPLOAD_BYTES) {
      setError('File exceeds maximum allowed size of 10MB.');
      return;
    }

    setUploadingDoc(true);
    setError(null);
    const reader = new FileReader();
    reader.onload = async () => {
      try {
        const uploaded = await uploadIdentityDocument(token, {
          document_type: docType,
          document_name: file.name,
          mime_type: file.type || 'application/octet-stream',
          file_content: reader.result as string,
        });
        setDocuments((prev) => [uploaded, ...prev]);
        setSelectedDocIDs((prev) => [...prev, uploaded.id]);
        setActionSuccess(`Document "${file.name}" uploaded (SHA-256: ${uploaded.sha256_hash.slice(0, 10)}...)`);
        setTimeout(() => setActionSuccess(null), 4000);
      } catch (uploadErr: unknown) {
        setError(uploadErr instanceof Error ? uploadErr.message : 'Failed to upload document');
      } finally {
        setUploadingDoc(false);
      }
    };
    reader.onerror = () => {
      setError('Failed to read selected file.');
      setUploadingDoc(false);
    };
    reader.readAsDataURL(file);
  };

  const handleSubmitAmendment = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!token) return;

    setSubmittingAmendment(true);
    setError(null);
    try {
      const requestedChanges: Record<string, string> = {};
      if (amendForm.legal_name && amendForm.legal_name !== profile?.legal_name) {
        requestedChanges.legal_name = amendForm.legal_name.trim();
      }
      if (amendForm.date_of_birth && amendForm.date_of_birth !== profile?.date_of_birth) {
        requestedChanges.date_of_birth = amendForm.date_of_birth.trim();
      }
      if (amendForm.gender && amendForm.gender !== profile?.gender) {
        requestedChanges.gender = amendForm.gender.trim();
      }
      if (amendForm.address_line1 && amendForm.address_line1 !== profile?.address_line1) {
        requestedChanges.address_line1 = amendForm.address_line1.trim();
      }
      if (amendForm.city && amendForm.city !== profile?.city) {
        requestedChanges.city = amendForm.city.trim();
      }
      if (amendForm.state && amendForm.state !== profile?.state) {
        requestedChanges.state = amendForm.state.trim();
      }
      if (amendForm.postal_code && amendForm.postal_code !== profile?.postal_code) {
        requestedChanges.postal_code = amendForm.postal_code.trim();
      }

      if (Object.keys(requestedChanges).length === 0) {
        setError('Please modify at least one field to submit an amendment request.');
        return;
      }

      const newAmend = await createAmendmentRequest(token, {
        requested_changes: requestedChanges,
        justification: amendForm.justification.trim() || 'Profile attribute amendment with supporting proof documents',
        document_ids: selectedDocIDs,
      });

      setAmendments((prev) => [newAmend, ...prev]);
      setShowAmendmentModal(false);
      setActionSuccess('Identity Amendment Request submitted for admin verification!');
      setActiveTab('amendments');
      setTimeout(() => setActionSuccess(null), 5000);
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : 'Failed to submit amendment request');
    } finally {
      setSubmittingAmendment(false);
    }
  };

  const handleConsent = async (requestId: string, approved: boolean) => {
    if (!token) return;
    try {
      await respondVerificationRequest(token, requestId, approved);
      setActionSuccess(approved ? 'Verification request approved with selective claims.' : 'Verification request denied.');
      const updated = await getPendingVerificationRequests(token);
      setRequests(updated || []);
      setTimeout(() => setActionSuccess(null), 4000);
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : 'Failed to process request');
    }
  };

  const handleInspectW3C = async (credId: string) => {
    setLoadingVC(true);
    try {
      const vcData = await getCredentialW3C(credId);
      setSelectedVC(vcData);
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : 'Failed to load W3C credential');
    } finally {
      setLoadingVC(false);
    }
  };

  const handleViewDID = async () => {
    if (!identity?.eka_id) return;
    setLoadingDID(true);
    try {
      const doc = await getDIDDocument(`did:eka:${identity.eka_id}`);
      setDidDoc(doc);
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : 'Failed to resolve DID document');
    } finally {
      setLoadingDID(false);
    }
  };

  const toggleScope = (scope: string) => {
    setQrScopes((prev) =>
      prev.includes(scope) ? prev.filter((s) => s !== scope) : [...prev, scope]
    );
  };

  if (authLoading || loading) {
    return (
      <div className="min-h-[70vh] flex items-center justify-center">
        <div className="text-center space-y-3">
          <RefreshCw className="w-8 h-8 text-teal-700 animate-spin mx-auto" />
          <p className="text-sm font-medium text-slate-600">Loading secure identity credentials...</p>
        </div>
      </div>
    );
  }

  if (error && !identity) {
    return (
      <div className="max-w-2xl mx-auto my-12 p-6 bg-white rounded-2xl border border-slate-200 shadow-sm text-center">
        <AlertCircle className="w-10 h-10 text-rose-600 mx-auto mb-3" />
        <h3 className="text-lg font-bold text-slate-900">Session Error</h3>
        <p className="text-sm text-slate-600 mt-1 mb-4">{error}</p>
        <button
          onClick={() => {
            logout();
            router.push('/login');
          }}
          className="px-4 py-2 bg-teal-700 text-white text-sm font-semibold rounded-lg shadow"
        >
          Return to Sign In
        </button>
      </div>
    );
  }

  return (
    <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
      <div className="bg-gradient-to-r from-slate-900 via-slate-800 to-teal-900 rounded-2xl p-6 sm:p-8 text-white shadow-lg mb-8">
        <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-6">
          <div className="flex items-center space-x-4">
            <div className="w-16 h-16 rounded-full p-0.5 bg-teal-400">
              {profile?.profile_photo_url ? (
                <img
                  src={profile.profile_photo_url}
                  alt={profile.legal_name}
                  className="w-full h-full rounded-full object-cover"
                />
              ) : (
                <div className="w-full h-full rounded-full bg-slate-800 flex items-center justify-center font-bold text-teal-300 text-xl">
                  {profile?.legal_name?.charAt(0) || 'U'}
                </div>
              )}
            </div>

            <div>
              <div className="flex items-center space-x-2">
                <h1 className="text-2xl font-extrabold tracking-tight">{profile?.legal_name}</h1>
                <span className="flex items-center space-x-1 px-2 py-0.5 bg-emerald-500/20 border border-emerald-400/40 text-emerald-300 rounded-full text-xs font-semibold">
                  <CheckCircle2 className="w-3 h-3" />
                  <span>{identity?.status}</span>
                </span>
                {sseConnected && (
                  <span className="flex items-center space-x-1 px-2 py-0.5 bg-teal-500/20 border border-teal-400/40 text-teal-300 rounded-full text-[11px] font-semibold">
                    <Radio className="w-3 h-3 text-emerald-400 animate-pulse" />
                    <span>Live SSE Stream</span>
                  </span>
                )}
              </div>
              <p className="text-slate-300 text-xs mt-0.5">{profile?.email} • {profile?.phone}</p>
              <div className="mt-1.5 flex items-center space-x-2">
                <span className="text-[11px] font-mono text-teal-300 bg-slate-950/60 px-2 py-0.5 rounded border border-teal-500/30">
                  did:eka:{identity?.eka_id}
                </span>
                <button
                  onClick={handleViewDID}
                  className="text-[11px] text-teal-300 hover:text-white underline font-medium flex items-center space-x-1"
                >
                  <FileCode className="w-3 h-3" />
                  <span>W3C DID Doc</span>
                </button>
              </div>
            </div>
          </div>

          <div className="flex items-center space-x-4 bg-slate-950/60 border border-slate-700/80 p-3.5 rounded-xl">
            <div>
              <p className="text-[10px] text-teal-400 uppercase tracking-widest font-semibold">Public EKA ID</p>
              <p className="font-mono text-lg sm:text-xl font-bold tracking-wider text-white">
                {identity?.eka_id}
              </p>
            </div>
            <div className="border-l border-slate-700 pl-4">
              <p className="text-[10px] text-slate-400 uppercase tracking-widest font-semibold">Verification</p>
              <p className="text-xs font-bold text-emerald-400 flex items-center space-x-1 mt-0.5">
                <CheckCircle2 className="w-3.5 h-3.5" />
                <span>{identity?.verification_level?.replace(/_/g, ' ')}</span>
              </p>
            </div>
          </div>
        </div>
      </div>

      {liveEventMessage && (
        <div className="mb-6 p-4 rounded-xl bg-amber-50 border border-amber-300 text-amber-900 text-sm flex items-center justify-between shadow-sm">
          <div className="flex items-center space-x-2">
            <Zap className="w-5 h-5 text-amber-600 flex-shrink-0 animate-pulse" />
            <span className="font-semibold">{liveEventMessage}</span>
          </div>
          <button
            onClick={() => {
              setLiveEventMessage(null);
              setActiveTab('requests');
            }}
            className="px-3 py-1 bg-amber-600 hover:bg-amber-700 text-white rounded-lg text-xs font-bold transition"
          >
            Review Now
          </button>
        </div>
      )}

      {actionSuccess && (
        <div className="mb-6 p-4 rounded-xl bg-emerald-50 border border-emerald-200 text-emerald-800 text-sm flex items-center space-x-2">
          <CheckCircle2 className="w-5 h-5 flex-shrink-0" />
          <span>{actionSuccess}</span>
        </div>
      )}

      {error && identity && (
        <div className="mb-6 p-4 rounded-xl bg-rose-50 border border-rose-200 text-rose-800 text-sm flex items-center space-x-2">
          <AlertCircle className="w-5 h-5 flex-shrink-0" />
          <span>{error}</span>
        </div>
      )}

      <div className="flex overflow-x-auto space-x-2 border-b border-slate-200 pb-2 mb-8">
        {[
          { id: 'identity', label: 'My Identity', icon: Shield },
          { id: 'card', label: 'Digital Card', icon: Award },
          { id: 'qr', label: 'QR Studio', icon: QrCode },
          { id: 'requests', label: `Consent Requests (${requests.length})`, icon: UserCheck },
          { id: 'credentials', label: `Credentials (${credentials.length})`, icon: Key },
          { id: 'amendments', label: `Amendments & KYC (${amendments.length})`, icon: FileText },
          { id: 'privacy', label: 'Privacy & Rights', icon: Eye },
        ].map((tab) => {
          const Icon = tab.icon;
          const isActive = activeTab === tab.id;
          return (
            <button
              key={tab.id}
              onClick={() => setActiveTab(tab.id as typeof activeTab)}
              className={`flex items-center space-x-2 px-4 py-2 rounded-lg text-xs sm:text-sm font-semibold whitespace-nowrap transition ${
                isActive
                  ? 'bg-teal-700 text-white shadow-sm'
                  : 'text-slate-600 hover:text-slate-900 hover:bg-slate-100'
              }`}
            >
              <Icon className="w-4 h-4" />
              <span>{tab.label}</span>
            </button>
          );
        })}
      </div>

      {activeTab === 'identity' && identity && profile && (
        <IdentityOverviewTab
          identity={identity}
          profile={profile}
          qrUrl={generatedQR?.verify_url}
          onRequestAmendment={() => setShowAmendmentModal(true)}
        />
      )}

      {activeTab === 'card' && identity && profile && (
        <div className="flex flex-col items-center py-4">
          <div className="text-center max-w-lg mb-6">
            <h3 className="text-xl font-bold text-slate-900">Your Official Digital EKA ID Card</h3>
            <p className="text-xs text-slate-500 mt-1">
              Download, print, or present this credential for secure platform verification.
            </p>
          </div>
          <DigitalEkaCard identity={identity} profile={profile} qrUrl={generatedQR?.verify_url} />
        </div>
      )}

      {activeTab === 'qr' && (
        <QRStudioTab
          qrScopes={qrScopes}
          qrDuration={qrDuration}
          qrGenerating={qrGenerating}
          generatedQR={generatedQR}
          onToggleScope={toggleScope}
          onDurationChange={setQrDuration}
          onGenerate={handleGenerateCustomQR}
        />
      )}

      {activeTab === 'requests' && (
        <ConsentRequestsTab requests={requests} onRespond={handleConsent} />
      )}

      {activeTab === 'credentials' && (
        <CredentialsTab
          credentials={credentials}
          loadingVC={loadingVC}
          loadingDID={loadingDID}
          onInspectVC={handleInspectW3C}
          onViewDID={handleViewDID}
        />
      )}

      {activeTab === 'amendments' && (
        <AmendmentsTab
          amendments={amendments}
          documents={documents}
          docType={docType}
          uploadingDoc={uploadingDoc}
          onDocTypeChange={setDocType}
          onFileUpload={handleFileUpload}
          onOpenModal={() => setShowAmendmentModal(true)}
        />
      )}

      {activeTab === 'privacy' && <PrivacyTab ekaId={identity?.eka_id} />}

      <JsonInspectorModal
        title="W3C Verifiable Credential (JSON-LD)"
        data={selectedVC}
        filename={selectedVC ? `w3c-credential-${selectedVC.id.split(':').pop()}.json` : 'credential.json'}
        downloadLabel="Download JSON-LD"
        onClose={() => setSelectedVC(null)}
      />

      <JsonInspectorModal
        title="W3C Decentralized Identifier (DID) Document"
        data={didDoc}
        filename="did-document.json"
        textColorClass="text-cyan-300"
        copyLabel="Copy DID Doc"
        downloadLabel="Download DID JSON"
        onClose={() => setDidDoc(null)}
      />

      <AmendmentRequestModal
        isOpen={showAmendmentModal}
        form={amendForm}
        documents={documents}
        selectedDocIDs={selectedDocIDs}
        docType={docType}
        uploadingDoc={uploadingDoc}
        submitting={submittingAmendment}
        onFormChange={setAmendForm}
        onToggleDoc={handleToggleDocSelection}
        onDocTypeChange={setDocType}
        onFileUpload={handleFileUpload}
        onSubmit={handleSubmitAmendment}
        onClose={() => setShowAmendmentModal(false)}
      />
    </div>
  );
}
