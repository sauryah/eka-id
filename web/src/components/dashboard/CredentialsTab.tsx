import React from 'react';
import { FileCode } from 'lucide-react';
import { Credential } from '@/lib/api';

interface CredentialsTabProps {
  credentials: Credential[];
  loadingVC: boolean;
  loadingDID: boolean;
  onInspectVC: (credId: string) => void;
  onViewDID: () => void;
}

export default function CredentialsTab({
  credentials,
  loadingVC,
  loadingDID,
  onInspectVC,
  onViewDID,
}: CredentialsTabProps) {
  return (
    <div className="bg-white p-6 rounded-2xl border border-slate-200 shadow-sm space-y-6">
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
        <div>
          <h3 className="font-bold text-slate-900 text-base">Verifiable Credentials (W3C Standard)</h3>
          <p className="text-xs text-slate-500 mt-0.5">
            Cryptographically signed claims compliant with the W3C Verifiable Credentials Data Model v1.1/v2.0.
          </p>
        </div>
        <button
          onClick={onViewDID}
          disabled={loadingDID}
          className="inline-flex items-center space-x-1.5 px-3 py-1.5 rounded-lg border border-slate-200 bg-slate-50 text-slate-700 text-xs font-semibold hover:bg-slate-100 transition shadow-sm disabled:opacity-50"
        >
          <FileCode className="w-3.5 h-3.5 text-teal-700" />
          <span>{loadingDID ? 'Resolving...' : 'Resolve Subject DID Document'}</span>
        </button>
      </div>

      {credentials.length === 0 ? (
        <div className="p-12 text-center text-slate-400 text-sm">
          No credentials registered yet.
        </div>
      ) : (
        <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
          {credentials.map((cred) => (
            <div
              key={cred.id}
              className="p-5 rounded-xl border border-slate-200 bg-slate-50 space-y-3 text-xs flex flex-col justify-between"
            >
              <div className="space-y-2">
                <div className="flex items-center justify-between">
                  <span className="font-bold text-slate-900 uppercase tracking-wider text-[11px]">{cred.type}</span>
                  <span className="px-2 py-0.5 rounded-full bg-teal-100 text-teal-800 font-semibold text-[10px]">
                    {cred.status}
                  </span>
                </div>
                <p className="font-semibold text-slate-800 text-sm">{cred.issuer_name}</p>
                <p className="text-slate-500">Method: {cred.verification_method}</p>
                {cred.metadata && (
                  <div className="p-2 rounded bg-white border border-slate-100 font-mono text-[11px] text-slate-600">
                    {JSON.stringify(cred.metadata)}
                  </div>
                )}
                <p className="text-[10px] text-slate-400">Issued: {new Date(cred.issued_at).toLocaleDateString()}</p>
              </div>

              <div className="pt-2 border-t border-slate-200 flex items-center justify-between gap-2">
                <button
                  onClick={() => onInspectVC(cred.id)}
                  disabled={loadingVC}
                  className="inline-flex items-center space-x-1 px-2.5 py-1 rounded bg-teal-700 text-white font-semibold text-[11px] hover:bg-teal-800 transition disabled:opacity-50"
                >
                  <FileCode className="w-3 h-3" />
                  <span>Inspect W3C VC</span>
                </button>
                <span className="text-[10px] text-slate-400 font-mono">W3C VC JSON-LD</span>
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
