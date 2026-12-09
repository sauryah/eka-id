import React from 'react';
import { FileText, X, RefreshCw } from 'lucide-react';
import { IdentityDocument } from '@/lib/api';

export interface AmendmentFormState {
  legal_name: string;
  date_of_birth: string;
  gender: string;
  address_line1: string;
  city: string;
  state: string;
  postal_code: string;
  justification: string;
}

interface AmendmentRequestModalProps {
  isOpen: boolean;
  form: AmendmentFormState;
  documents: IdentityDocument[];
  selectedDocIDs: string[];
  docType: string;
  uploadingDoc: boolean;
  submitting: boolean;
  onFormChange: (next: AmendmentFormState) => void;
  onToggleDoc: (docId: string) => void;
  onDocTypeChange: (value: string) => void;
  onFileUpload: (e: React.ChangeEvent<HTMLInputElement>) => void;
  onSubmit: (e: React.FormEvent) => void;
  onClose: () => void;
}

export default function AmendmentRequestModal({
  isOpen,
  form,
  documents,
  selectedDocIDs,
  docType,
  uploadingDoc,
  submitting,
  onFormChange,
  onToggleDoc,
  onDocTypeChange,
  onFileUpload,
  onSubmit,
  onClose,
}: AmendmentRequestModalProps) {
  if (!isOpen) return null;

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-900/60 backdrop-blur-sm">
      <div className="bg-white rounded-2xl max-w-2xl w-full p-6 shadow-2xl border border-slate-200 max-h-[90vh] flex flex-col">
        <div className="flex items-center justify-between pb-3 border-b border-slate-100">
          <div className="flex items-center space-x-2">
            <FileText className="w-5 h-5 text-teal-700" />
            <div>
              <h3 className="font-bold text-slate-900 text-base">Request Profile Attribute Amendment</h3>
              <p className="text-[11px] text-slate-500">Submit official updates with cryptographic proof documents</p>
            </div>
          </div>
          <button
            onClick={onClose}
            className="p-1 rounded-lg hover:bg-slate-100 text-slate-400 hover:text-slate-600 transition"
          >
            <X className="w-5 h-5" />
          </button>
        </div>

        <form onSubmit={onSubmit} className="space-y-4 my-4 overflow-y-auto flex-grow pr-1">
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div>
              <label className="block text-xs font-semibold text-slate-700 mb-1">Legal Name</label>
              <input
                type="text"
                value={form.legal_name}
                onChange={(e) => onFormChange({ ...form, legal_name: e.target.value })}
                placeholder="Full legal name"
                className="w-full text-xs p-2.5 rounded-lg border border-slate-300 focus:ring-1 focus:ring-teal-700 focus:border-teal-700"
              />
            </div>

            <div>
              <label className="block text-xs font-semibold text-slate-700 mb-1">Date of Birth</label>
              <input
                type="date"
                value={form.date_of_birth}
                onChange={(e) => onFormChange({ ...form, date_of_birth: e.target.value })}
                className="w-full text-xs p-2.5 rounded-lg border border-slate-300 focus:ring-1 focus:ring-teal-700 focus:border-teal-700"
              />
            </div>

            <div>
              <label className="block text-xs font-semibold text-slate-700 mb-1">Gender</label>
              <select
                value={form.gender}
                onChange={(e) => onFormChange({ ...form, gender: e.target.value })}
                className="w-full text-xs p-2.5 rounded-lg border border-slate-300 bg-white focus:ring-1 focus:ring-teal-700"
              >
                <option value="MALE">Male</option>
                <option value="FEMALE">Female</option>
                <option value="OTHER">Other</option>
              </select>
            </div>

            <div>
              <label className="block text-xs font-semibold text-slate-700 mb-1">Residential Street Address</label>
              <input
                type="text"
                value={form.address_line1}
                onChange={(e) => onFormChange({ ...form, address_line1: e.target.value })}
                placeholder="Street address line"
                className="w-full text-xs p-2.5 rounded-lg border border-slate-300 focus:ring-1 focus:ring-teal-700 focus:border-teal-700"
              />
            </div>

            <div>
              <label className="block text-xs font-semibold text-slate-700 mb-1">City</label>
              <input
                type="text"
                value={form.city}
                onChange={(e) => onFormChange({ ...form, city: e.target.value })}
                placeholder="City"
                className="w-full text-xs p-2.5 rounded-lg border border-slate-300 focus:ring-1 focus:ring-teal-700 focus:border-teal-700"
              />
            </div>

            <div>
              <label className="block text-xs font-semibold text-slate-700 mb-1">State / Province</label>
              <input
                type="text"
                value={form.state}
                onChange={(e) => onFormChange({ ...form, state: e.target.value })}
                placeholder="State"
                className="w-full text-xs p-2.5 rounded-lg border border-slate-300 focus:ring-1 focus:ring-teal-700 focus:border-teal-700"
              />
            </div>

            <div>
              <label className="block text-xs font-semibold text-slate-700 mb-1">Postal Code</label>
              <input
                type="text"
                value={form.postal_code}
                onChange={(e) => onFormChange({ ...form, postal_code: e.target.value })}
                placeholder="Postal / ZIP Code"
                className="w-full text-xs p-2.5 rounded-lg border border-slate-300 focus:ring-1 focus:ring-teal-700 focus:border-teal-700"
              />
            </div>
          </div>

          <div>
            <label className="block text-xs font-semibold text-slate-700 mb-1">Justification / Reason for Amendment</label>
            <textarea
              rows={2}
              required
              value={form.justification}
              onChange={(e) => onFormChange({ ...form, justification: e.target.value })}
              placeholder="e.g., Legal name update as per Gazette Notification #2026-B or address relocation."
              className="w-full text-xs p-2.5 rounded-lg border border-slate-300 focus:ring-1 focus:ring-teal-700"
            />
          </div>

          <div className="space-y-2 border-t border-slate-100 pt-3">
            <div className="flex items-center justify-between">
              <label className="block text-xs font-semibold text-slate-700">Attach Verified KYC Proof Documents</label>
              <span className="text-[11px] text-teal-700 font-semibold">{selectedDocIDs.length} Selected</span>
            </div>

            {documents.length === 0 ? (
              <div className="p-3 bg-slate-50 border border-slate-200 rounded-lg text-xs text-slate-500">
                No documents currently in your KYC vault. Please upload a supporting document below first.
              </div>
            ) : (
              <div className="space-y-1.5 max-h-36 overflow-y-auto p-2 bg-slate-50 rounded-lg border border-slate-200">
                {documents.map((doc) => (
                  <label
                    key={doc.id}
                    className="flex items-center space-x-2.5 p-2 rounded bg-white border border-slate-200 hover:bg-teal-50/50 cursor-pointer text-xs"
                  >
                    <input
                      type="checkbox"
                      checked={selectedDocIDs.includes(doc.id)}
                      onChange={() => onToggleDoc(doc.id)}
                      className="rounded text-teal-700 focus:ring-teal-600 w-4 h-4"
                    />
                    <div className="flex-1 truncate">
                      <span className="font-semibold text-slate-800">{doc.document_name}</span>
                      <span className="text-[10px] text-slate-500 ml-2 font-mono">[{doc.document_type}]</span>
                      <p className="text-[10px] text-slate-400 font-mono truncate">SHA-256: {doc.sha256_hash}</p>
                    </div>
                  </label>
                ))}
              </div>
            )}

            <div className="p-2.5 bg-teal-50/60 border border-teal-200/80 rounded-lg space-y-2">
              <span className="text-[11px] font-bold text-teal-900 block">Or upload a new proof file right now (max 10MB):</span>
              <div className="flex flex-col sm:flex-row items-stretch sm:items-center gap-2">
                <select
                  value={docType}
                  onChange={(e) => onDocTypeChange(e.target.value)}
                  className="text-xs p-1.5 rounded border border-teal-300 bg-white text-slate-800"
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
                <input
                  type="file"
                  accept=".pdf,image/png,image/jpeg,image/webp"
                  onChange={onFileUpload}
                  disabled={uploadingDoc}
                  className="text-xs text-slate-600 file:mr-2 file:py-1 file:px-2.5 file:rounded file:border-0 file:text-[11px] file:font-semibold file:bg-teal-700 file:text-white hover:file:bg-teal-800 cursor-pointer"
                />
                {uploadingDoc && (
                  <span className="text-xs text-teal-700 font-semibold flex items-center space-x-1">
                    <RefreshCw className="w-3.5 h-3.5 animate-spin" />
                    <span>Hashing...</span>
                  </span>
                )}
              </div>
            </div>
          </div>

          <div className="pt-3 border-t border-slate-100 flex items-center justify-end space-x-3">
            <button
              type="button"
              onClick={onClose}
              className="px-4 py-2 rounded-lg text-slate-600 hover:bg-slate-100 text-xs font-semibold transition"
            >
              Cancel
            </button>
            <button
              type="submit"
              disabled={submitting}
              className="px-5 py-2 bg-teal-700 hover:bg-teal-800 disabled:opacity-50 text-white text-xs font-bold rounded-lg shadow-sm transition flex items-center space-x-1.5"
            >
              {submitting && <RefreshCw className="w-3.5 h-3.5 animate-spin" />}
              <span>Submit for Verification</span>
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}
