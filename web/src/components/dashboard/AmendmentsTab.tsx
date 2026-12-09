import React from 'react';
import {
  FileText, Plus, FileCheck, CheckCircle2, XCircle, RefreshCw, Lock
} from 'lucide-react';
import { AmendmentRequest, IdentityDocument } from '@/lib/api';

interface AmendmentsTabProps {
  amendments: AmendmentRequest[];
  documents: IdentityDocument[];
  docType: string;
  uploadingDoc: boolean;
  onDocTypeChange: (value: string) => void;
  onFileUpload: (e: React.ChangeEvent<HTMLInputElement>) => void;
  onOpenModal: () => void;
}

export default function AmendmentsTab({
  amendments,
  documents,
  docType,
  uploadingDoc,
  onDocTypeChange,
  onFileUpload,
  onOpenModal,
}: AmendmentsTabProps) {
  return (
    <div className="space-y-8">
      <div className="bg-white p-6 rounded-2xl border border-slate-200 shadow-sm flex flex-col sm:flex-row sm:items-center justify-between gap-4">
        <div>
          <h3 className="font-bold text-slate-900 text-base flex items-center space-x-2">
            <FileText className="w-5 h-5 text-teal-700" />
            <span>Identity Amendment & KYC Vault</span>
          </h3>
          <p className="text-xs text-slate-500 mt-0.5">
            Submit verified profile updates with cryptographic proof documents (SHA-256 non-repudiation).
          </p>
        </div>
        <button
          onClick={onOpenModal}
          className="inline-flex items-center space-x-1.5 px-4 py-2 bg-teal-700 hover:bg-teal-800 text-white rounded-lg text-xs font-semibold shadow-sm transition"
        >
          <Plus className="w-4 h-4" />
          <span>New Amendment Request</span>
        </button>
      </div>

      <div className="bg-white p-6 rounded-2xl border border-slate-200 shadow-sm space-y-6">
        <div className="flex items-center justify-between">
          <h4 className="font-bold text-slate-900 text-sm">Amendment Requests History</h4>
          <span className="text-xs text-slate-500">{amendments.length} Total Requests</span>
        </div>

        {amendments.length === 0 ? (
          <div className="p-12 text-center text-slate-400 text-xs border border-dashed border-slate-200 rounded-xl">
            <FileCheck className="w-8 h-8 mx-auto mb-2 text-slate-300" />
            No amendment requests submitted. Click &quot;New Amendment Request&quot; above to request profile modifications.
          </div>
        ) : (
          <div className="space-y-4">
            {amendments.map((amend) => (
              <div key={amend.id} className="p-5 rounded-xl border border-slate-200 bg-slate-50 space-y-4">
                <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-2 border-b border-slate-200/80 pb-3">
                  <div className="flex items-center space-x-2">
                    <span className="font-mono text-xs font-bold text-slate-700">REQ-{amend.id.slice(0, 8)}</span>
                    <span
                      className={`px-2.5 py-0.5 rounded-full text-[11px] font-bold uppercase tracking-wider ${
                        amend.status === 'APPROVED'
                          ? 'bg-emerald-100 text-emerald-800 border border-emerald-300'
                          : amend.status === 'REJECTED'
                          ? 'bg-rose-100 text-rose-800 border border-rose-300'
                          : 'bg-amber-100 text-amber-800 border border-amber-300'
                      }`}
                    >
                      {amend.status}
                    </span>
                  </div>
                  <span className="text-[11px] text-slate-400">
                    Submitted: {new Date(amend.created_at).toLocaleString()}
                  </span>
                </div>

                <div className="text-xs text-slate-700">
                  <span className="font-semibold text-slate-900">Reason / Justification: </span>
                  <span>{amend.justification}</span>
                </div>

                <div className="border border-slate-200 rounded-lg overflow-hidden bg-white">
                  <table className="w-full text-left text-xs">
                    <thead className="bg-slate-100 text-slate-600 font-semibold uppercase text-[10px] tracking-wider border-b border-slate-200">
                      <tr>
                        <th className="py-2 px-3">Field</th>
                        <th className="py-2 px-3">Previous Value (Snapshot)</th>
                        <th className="py-2 px-3">Requested Value</th>
                      </tr>
                    </thead>
                    <tbody className="divide-y divide-slate-100 font-mono text-[11px]">
                      {Object.entries(amend.requested_changes || {}).map(([key, newVal]) => {
                        const prevVal = amend.current_values?.[key] ?? amend.snapshot_prev_values?.[key] ?? '(none)';
                        return (
                          <tr key={key} className="hover:bg-slate-50/60">
                            <td className="py-2 px-3 font-semibold text-slate-800 capitalize font-sans">
                              {key.replace(/_/g, ' ')}
                            </td>
                            <td className="py-2 px-3 text-slate-400 line-through">{String(prevVal)}</td>
                            <td className="py-2 px-3 text-teal-700 font-bold">{String(newVal)}</td>
                          </tr>
                        );
                      })}
                    </tbody>
                  </table>
                </div>

                {amend.documents && amend.documents.length > 0 && (
                  <div className="space-y-1.5 pt-1">
                    <span className="text-[11px] font-semibold text-slate-700">
                      Attached Proof Documents ({amend.documents.length}):
                    </span>
                    <div className="flex flex-wrap gap-2">
                      {amend.documents.map((doc) => (
                        <div
                          key={doc.id}
                          className="p-2 rounded-lg bg-white border border-slate-200 text-xs flex items-center space-x-2 shadow-xs"
                        >
                          <FileCheck className="w-3.5 h-3.5 text-teal-700 flex-shrink-0" />
                          <div>
                            <span className="font-semibold text-slate-800">{doc.document_name}</span>
                            <span className="text-[10px] text-slate-500 ml-1.5 font-mono">[{doc.document_type}]</span>
                            <p className="text-[10px] text-slate-400 font-mono">SHA-256: {doc.sha256_hash.slice(0, 16)}...</p>
                          </div>
                        </div>
                      ))}
                    </div>
                  </div>
                )}

                {amend.status === 'APPROVED' && (
                  <div className="p-3 bg-emerald-50 border border-emerald-200 rounded-lg text-xs text-emerald-800 flex items-center space-x-2">
                    <CheckCircle2 className="w-4 h-4 text-emerald-600 flex-shrink-0" />
                    <span>
                      Approved by <strong>{amend.reviewed_by || 'System Admin'}</strong> on{' '}
                      {amend.reviewed_at ? new Date(amend.reviewed_at).toLocaleString() : 'N/A'}. Profile updated.
                    </span>
                  </div>
                )}

                {amend.status === 'REJECTED' && (
                  <div className="p-3 bg-rose-50 border border-rose-200 rounded-lg text-xs text-rose-800 flex items-start space-x-2">
                    <XCircle className="w-4 h-4 text-rose-600 flex-shrink-0 mt-0.5" />
                    <div>
                      <p className="font-bold">Amendment Rejected:</p>
                      <p className="mt-0.5">{amend.rejection_reason || 'Supporting document verification could not be authenticated.'}</p>
                    </div>
                  </div>
                )}
              </div>
            ))}
          </div>
        )}
      </div>

      <div className="bg-white p-6 rounded-2xl border border-slate-200 shadow-sm space-y-6">
        <div>
          <h4 className="font-bold text-slate-900 text-sm">Cryptographic KYC Document Vault</h4>
          <p className="text-xs text-slate-500 mt-0.5">
            Uploaded documents are cryptographically hashed (SHA-256) for non-repudiation and immutable verification.
          </p>
        </div>

        <div className="p-4 rounded-xl bg-slate-50 border border-slate-200 space-y-3">
          <span className="text-xs font-bold text-slate-800">Upload New Supporting Document</span>
          <div className="grid grid-cols-1 sm:grid-cols-3 gap-3">
            <div>
              <label className="block text-[11px] font-semibold text-slate-600 mb-1">Document Category</label>
              <select
                value={docType}
                onChange={(e) => onDocTypeChange(e.target.value)}
                className="w-full text-xs p-2 rounded-lg border border-slate-300 bg-white text-slate-800 focus:ring-1 focus:ring-teal-700"
              >
                <option value="PASSPORT">Passport</option>
                <option value="NATIONAL_ID">National ID / Aadhaar</option>
                <option value="BIRTH_CERTIFICATE">Birth Certificate</option>
                <option value="DRIVING_LICENSE">Driving License</option>
                <option value="UTILITY_BILL">Utility Bill (Address Proof)</option>
                <option value="MARRIAGE_CERTIFICATE">Marriage Certificate</option>
                <option value="GAZETTE_NOTIFICATION">Gazette Notification</option>
                <option value="OTHER">Other Proof Document</option>
              </select>
            </div>

            <div className="sm:col-span-2">
              <label className="block text-[11px] font-semibold text-slate-600 mb-1">Select File (PDF, PNG, JPG, max 10MB)</label>
              <div className="flex items-center space-x-2">
                <input
                  type="file"
                  accept=".pdf,image/png,image/jpeg,image/webp"
                  onChange={onFileUpload}
                  disabled={uploadingDoc}
                  className="text-xs text-slate-600 file:mr-2 file:py-1.5 file:px-3 file:rounded-lg file:border-0 file:text-xs file:font-semibold file:bg-teal-700 file:text-white hover:file:bg-teal-800 cursor-pointer"
                />
                {uploadingDoc && (
                  <span className="text-xs text-teal-700 font-semibold flex items-center space-x-1">
                    <RefreshCw className="w-3.5 h-3.5 animate-spin" />
                    <span>Hashing & Storing...</span>
                  </span>
                )}
              </div>
            </div>
          </div>
        </div>

        {documents.length === 0 ? (
          <div className="p-8 text-center text-slate-400 text-xs border border-dashed border-slate-200 rounded-xl">
            No documents uploaded yet in your KYC vault.
          </div>
        ) : (
          <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
            {documents.map((doc) => (
              <div
                key={doc.id}
                className="p-3.5 rounded-xl border border-slate-200 bg-white hover:border-teal-200 transition space-y-2 shadow-xs"
              >
                <div className="flex items-center justify-between">
                  <div className="flex items-center space-x-2 truncate">
                    <FileText className="w-4 h-4 text-teal-700 flex-shrink-0" />
                    <span className="font-semibold text-xs text-slate-900 truncate">{doc.document_name}</span>
                  </div>
                  <span className="px-2 py-0.5 rounded bg-teal-50 text-teal-800 border border-teal-200 text-[10px] font-bold">
                    {doc.document_type}
                  </span>
                </div>

                <div className="space-y-1 text-[11px] text-slate-500 font-mono">
                  <div className="flex items-center justify-between">
                    <span>MIME: {doc.mime_type}</span>
                    <span>{new Date(doc.created_at).toLocaleDateString()}</span>
                  </div>
                  <div className="p-1.5 bg-slate-50 rounded border border-slate-100 flex items-center justify-between">
                    <span className="truncate text-[10px] text-slate-600 font-mono">SHA: {doc.sha256_hash}</span>
                    <Lock className="w-3 h-3 text-emerald-600 flex-shrink-0 ml-1" />
                  </div>
                </div>
              </div>
            ))}
          </div>
        )}
      </div>
    </div>
  );
}
