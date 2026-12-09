import React from 'react';
import { CheckCircle2 } from 'lucide-react';
import { VerificationRequest } from '@/lib/api';

interface ConsentRequestsTabProps {
  requests: VerificationRequest[];
  onRespond: (requestId: string, approved: boolean) => void;
}

export default function ConsentRequestsTab({ requests, onRespond }: ConsentRequestsTabProps) {
  return (
    <div className="bg-white p-6 rounded-2xl border border-slate-200 shadow-sm space-y-6">
      <div>
        <h3 className="font-bold text-slate-900 text-base">Incoming Verification Requests</h3>
        <p className="text-xs text-slate-500 mt-1">
          Third-party organizations can only access your attributes when you explicitly approve the request.
        </p>
      </div>

      {requests.length === 0 ? (
        <div className="p-12 text-center text-slate-400 text-sm">
          <CheckCircle2 className="w-8 h-8 mx-auto mb-2 text-emerald-500" />
          No pending verification requests at this time.
        </div>
      ) : (
        <div className="space-y-4">
          {requests.map((req) => (
            <div
              key={req.id}
              className="p-4 rounded-xl border border-slate-200 bg-slate-50 flex flex-col sm:flex-row sm:items-center justify-between gap-4"
            >
              <div className="space-y-1 text-xs">
                <div className="flex items-center space-x-2">
                  <span className="font-bold text-slate-900 text-sm">{req.org_name || 'Verified Organization'}</span>
                  <span className="px-2 py-0.5 rounded bg-amber-100 text-amber-800 text-[10px] font-semibold uppercase">
                    Pending Consent
                  </span>
                </div>
                <p className="text-slate-600">
                  <strong>Purpose:</strong> {req.purpose}
                </p>
                <p className="text-slate-500">
                  <strong>Requested Claims:</strong> {req.requested_scopes?.join(', ')}
                </p>
                <p className="text-slate-400 text-[11px]">
                  Expires: {new Date(req.expires_at).toLocaleDateString()}
                </p>
              </div>

              <div className="flex items-center space-x-2">
                <button
                  onClick={() => onRespond(req.id, false)}
                  className="px-3.5 py-1.5 bg-white border border-slate-300 text-rose-600 hover:bg-rose-50 text-xs font-semibold rounded-lg transition"
                >
                  Deny
                </button>
                <button
                  onClick={() => onRespond(req.id, true)}
                  className="px-4 py-1.5 bg-teal-700 hover:bg-teal-800 text-white text-xs font-semibold rounded-lg shadow-sm transition"
                >
                  Approve with Consent
                </button>
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
