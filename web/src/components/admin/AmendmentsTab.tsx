import React from 'react';
import {
  FileCheck, CheckCircle2, AlertTriangle, Lock, X, Check, XCircle
} from 'lucide-react';
import { AmendmentRequest } from '@/lib/api';

interface AmendmentsTabProps {
  amendments: AmendmentRequest[];
  onApprove: (amendmentId: string) => void;
  onStartReject: (amendmentId: string) => void;
}

export default function AmendmentsTab({
  amendments,
  onApprove,
  onStartReject,
}: AmendmentsTabProps) {
  const pendingCount = amendments.filter((a) => a.status === 'PENDING_REVIEW').length;

  return (
    <div className="space-y-6">
      <div className="bg-white p-6 rounded-2xl border border-slate-200 shadow-sm flex flex-col sm:flex-row sm:items-center justify-between gap-4">
        <div>
          <h3 className="font-bold text-slate-900 text-base flex items-center space-x-2">
            <FileCheck className="w-5 h-5 text-teal-700" />
            <span>Identity Amendment Verification Queue</span>
          </h3>
          <p className="text-xs text-slate-500 mt-0.5">
            Audit citizen-requested profile amendments, verify cryptographic SHA-256 KYC hashes, and approve updates.
          </p>
        </div>
        <span className="px-3 py-1 bg-teal-50 border border-teal-200 text-teal-800 rounded-full text-xs font-bold">
          {pendingCount} Pending Action
        </span>
      </div>

      {amendments.length === 0 ? (
        <div className="bg-white p-12 rounded-2xl border border-slate-200 text-center text-slate-400 text-sm">
          <CheckCircle2 className="w-8 h-8 text-emerald-500 mx-auto mb-2" />
          No identity amendment requests submitted yet.
        </div>
      ) : (
        <div className="space-y-5">
          {amendments.map((amend) => {
            const isPending = amend.status === 'PENDING_REVIEW';
            return (
              <div
                key={amend.id}
                className={`bg-white p-6 rounded-2xl border shadow-sm space-y-5 transition ${
                  isPending
                    ? 'border-amber-200 ring-1 ring-amber-100'
                    : amend.status === 'APPROVED'
                    ? 'border-emerald-200'
                    : 'border-slate-200 opacity-80'
                }`}
              >
                <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-2 border-b border-slate-100 pb-3">
                  <div className="flex items-center space-x-3">
                    <span className="font-mono text-xs font-bold text-slate-900 bg-slate-100 px-2.5 py-1 rounded-lg">
                      did:eka:{amend.eka_id || amend.identity_id}
                    </span>
                    <span className="font-mono text-xs text-slate-500">REQ-{amend.id.slice(0, 8)}</span>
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

                <div className="p-3 bg-slate-50 rounded-xl border border-slate-100 text-xs text-slate-700">
                  <span className="font-bold text-slate-900">Citizen Justification: </span>
                  <span>{amend.justification}</span>
                </div>

                <div>
                  <span className="text-xs font-bold text-slate-800 mb-2 block">Requested Attribute Mutations:</span>
                  <div className="border border-slate-200 rounded-xl overflow-hidden bg-white shadow-xs">
                    <table className="w-full text-left text-xs">
                      <thead className="bg-slate-100 text-slate-600 font-semibold uppercase text-[10px] tracking-wider border-b border-slate-200">
                        <tr>
                          <th className="py-2.5 px-4">Profile Field</th>
                          <th className="py-2.5 px-4">Current Snapshot Value</th>
                          <th className="py-2.5 px-4">Requested New Value</th>
                        </tr>
                      </thead>
                      <tbody className="divide-y divide-slate-100 font-mono text-[11px]">
                        {Object.entries(amend.requested_changes || {}).map(([key, newVal]) => {
                          const prevVal = amend.current_values?.[key] ?? amend.snapshot_prev_values?.[key] ?? '(none)';
                          return (
                            <tr key={key} className="hover:bg-slate-50/60">
                              <td className="py-2.5 px-4 font-semibold text-slate-800 capitalize font-sans">
                                {key.replace(/_/g, ' ')}
                              </td>
                              <td className="py-2.5 px-4 text-slate-400 line-through">
                                {String(prevVal)}
                              </td>
                              <td className="py-2.5 px-4 text-teal-800 font-bold bg-teal-50/40">
                                {String(newVal)}
                              </td>
                            </tr>
                          );
                        })}
                      </tbody>
                    </table>
                  </div>
                </div>

                <div className="space-y-2">
                  <span className="text-xs font-bold text-slate-800">
                    Attached Proof Documents ({amend.documents?.length || 0}):
                  </span>
                  {!amend.documents || amend.documents.length === 0 ? (
                    <div className="p-3 bg-amber-50 border border-amber-200 rounded-lg text-xs text-amber-800 flex items-center space-x-2">
                      <AlertTriangle className="w-4 h-4 text-amber-600 flex-shrink-0" />
                      <span>No KYC proof documents attached to this amendment request.</span>
                    </div>
                  ) : (
                    <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
                      {amend.documents.map((doc) => (
                        <div
                          key={doc.id}
                          className="p-3 rounded-xl bg-slate-50 border border-slate-200 space-y-1 text-xs"
                        >
                          <div className="flex items-center justify-between">
                            <span className="font-bold text-slate-900 truncate">{doc.document_name}</span>
                            <span className="px-2 py-0.5 rounded bg-teal-100 text-teal-800 text-[10px] font-bold">
                              {doc.document_type}
                            </span>
                          </div>
                          <div className="p-1.5 bg-white rounded border border-slate-200 text-[10px] font-mono text-slate-600 flex items-center justify-between">
                            <span className="truncate">SHA: {doc.sha256_hash}</span>
                            <Lock className="w-3 h-3 text-emerald-600 flex-shrink-0 ml-1" />
                          </div>
                        </div>
                      ))}
                    </div>
                  )}
                </div>

                {isPending && (
                  <div className="flex items-center justify-end space-x-3 pt-3 border-t border-slate-100">
                    <button
                      onClick={() => onStartReject(amend.id)}
                      className="px-4 py-2 bg-white border border-rose-300 text-rose-700 hover:bg-rose-50 text-xs font-semibold rounded-lg transition flex items-center space-x-1.5 shadow-xs"
                    >
                      <X className="w-3.5 h-3.5" />
                      <span>Reject Request</span>
                    </button>
                    <button
                      onClick={() => onApprove(amend.id)}
                      className="px-5 py-2 bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold rounded-lg shadow-sm transition flex items-center space-x-1.5"
                    >
                      <Check className="w-3.5 h-3.5" />
                      <span>Approve & Update Identity</span>
                    </button>
                  </div>
                )}

                {amend.status === 'APPROVED' && (
                  <div className="p-3.5 bg-emerald-50 border border-emerald-200 rounded-xl text-xs text-emerald-900 flex items-center space-x-2">
                    <CheckCircle2 className="w-4 h-4 text-emerald-600 flex-shrink-0" />
                    <span>
                      Approved by <strong>{amend.reviewed_by || 'System Admin'}</strong> on{' '}
                      {amend.reviewed_at ? new Date(amend.reviewed_at).toLocaleString() : 'N/A'}. Database profile updated.
                    </span>
                  </div>
                )}

                {amend.status === 'REJECTED' && (
                  <div className="p-3.5 bg-rose-50 border border-rose-200 rounded-xl text-xs text-rose-900 flex items-start space-x-2">
                    <XCircle className="w-4 h-4 text-rose-600 flex-shrink-0 mt-0.5" />
                    <div>
                      <span className="font-bold">Rejected by {amend.reviewed_by || 'System Admin'}: </span>
                      <span>{amend.rejection_reason || 'Verification standards not met.'}</span>
                    </div>
                  </div>
                )}
              </div>
            );
          })}
        </div>
      )}
    </div>
  );
}
