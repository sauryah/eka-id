import React from 'react';

interface PrivacyTabProps {
  ekaId?: string;
}

export default function PrivacyTab({ ekaId }: PrivacyTabProps) {
  return (
    <div className="bg-white p-6 rounded-2xl border border-slate-200 shadow-sm space-y-6 text-xs text-slate-600">
      <div>
        <h3 className="font-bold text-slate-900 text-base">Privacy & Data Architecture</h3>
        <p className="text-xs text-slate-500 mt-1">
          Your rights and architectural guarantees under EKA ID.
        </p>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
        <div className="p-4 rounded-xl bg-slate-50 border border-slate-200 space-y-2">
          <h4 className="font-bold text-slate-900 text-sm">Data Minimization</h4>
          <p className="leading-relaxed">
            EKA ID enforces strict data minimization. Verifiers only receive what you have explicitly authorized. No mass scanning or demographic profiling is permitted.
          </p>
        </div>

        <div className="p-4 rounded-xl bg-slate-50 border border-slate-200 space-y-2">
          <h4 className="font-bold text-slate-900 text-sm">Decentralized Identifiers (DID)</h4>
          <p className="leading-relaxed">
            Your public identifier (<code>did:eka:{ekaId}</code>) conforms to W3C DID Core 1.0. It resolves cryptographically without exposing backend database keys.
          </p>
        </div>

        <div className="p-4 rounded-xl bg-slate-50 border border-slate-200 space-y-2">
          <h4 className="font-bold text-slate-900 text-sm">Ephemeral QR Tokens</h4>
          <p className="leading-relaxed">
            QR codes generated on this device do not encode your name, address, or phone number. They point exclusively to short-lived signed tokens that expire automatically.
          </p>
        </div>

        <div className="p-4 rounded-xl bg-slate-50 border border-slate-200 space-y-2">
          <h4 className="font-bold text-slate-900 text-sm">W3C Verifiable Credentials</h4>
          <p className="leading-relaxed">
            All claims carry cryptographic tamper-evident Ed25519 signatures (Ed25519Signature2020), allowing verifiers worldwide to validate credential integrity.
          </p>
        </div>
      </div>
    </div>
  );
}
