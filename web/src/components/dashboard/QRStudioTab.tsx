import React, { useState } from 'react';
import { QRCodeSVG } from 'qrcode.react';
import { Copy, Check, ExternalLink } from 'lucide-react';
import Link from 'next/link';
import { QRTokenResponse } from '@/lib/api';

interface QRStudioTabProps {
  qrScopes: string[];
  qrDuration: number;
  qrGenerating: boolean;
  generatedQR: QRTokenResponse | null;
  onToggleScope: (scope: string) => void;
  onDurationChange: (minutes: number) => void;
  onGenerate: () => void;
}

const SCOPE_OPTIONS = [
  { id: 'identity_valid', label: 'Identity Validity Status (Required)', locked: true },
  { id: 'legal_name', label: 'Full Legal Name', locked: false },
  { id: 'dob', label: 'Date of Birth & Age Check', locked: false },
  { id: 'photo', label: 'Profile Photograph Match', locked: false },
  { id: 'city_state', label: 'City & State Only (No Street Address)', locked: false },
];

export default function QRStudioTab({
  qrScopes,
  qrDuration,
  qrGenerating,
  generatedQR,
  onToggleScope,
  onDurationChange,
  onGenerate,
}: QRStudioTabProps) {
  const [copiedUrl, setCopiedUrl] = useState(false);

  const handleCopyUrl = async () => {
    if (!generatedQR?.verify_url) return;
    await navigator.clipboard.writeText(generatedQR.verify_url);
    setCopiedUrl(true);
    setTimeout(() => setCopiedUrl(false), 2000);
  };

  return (
    <div className="grid grid-cols-1 md:grid-cols-2 gap-8">
      <div className="bg-white p-6 rounded-2xl border border-slate-200 shadow-sm space-y-6">
        <div>
          <h3 className="font-bold text-slate-900 text-base">Dynamic QR Generator</h3>
          <p className="text-xs text-slate-500 mt-1">
            Configure duration and which claims verifiers are authorized to see when scanning this QR.
          </p>
        </div>

        <div>
          <label className="block text-xs font-semibold text-slate-700 uppercase tracking-wider mb-2">
            Selective Disclosure Scopes
          </label>
          <div className="space-y-2">
            {SCOPE_OPTIONS.map((item) => (
              <label
                key={item.id}
                className="flex items-center space-x-3 p-2.5 rounded-lg border border-slate-200 hover:bg-slate-50 cursor-pointer text-xs"
              >
                <input
                  type="checkbox"
                  disabled={item.locked}
                  checked={item.locked || qrScopes.includes(item.id)}
                  onChange={() => onToggleScope(item.id)}
                  className="rounded text-teal-700 focus:ring-teal-600 w-4 h-4"
                />
                <span className="font-medium text-slate-800">{item.label}</span>
              </label>
            ))}
          </div>
        </div>

        <div>
          <label className="block text-xs font-semibold text-slate-700 uppercase tracking-wider mb-2">
            Token Expiration Window
          </label>
          <div className="grid grid-cols-3 gap-2">
            {[5, 15, 60].map((mins) => (
              <button
                key={mins}
                type="button"
                onClick={() => onDurationChange(mins)}
                className={`py-2 text-xs font-semibold rounded-lg border transition ${
                  qrDuration === mins
                    ? 'bg-teal-700 text-white border-teal-700 shadow-sm'
                    : 'bg-white text-slate-700 border-slate-200 hover:bg-slate-50'
                }`}
              >
                {mins} Minutes
              </button>
            ))}
          </div>
        </div>

        <button
          onClick={onGenerate}
          disabled={qrGenerating}
          className="w-full py-2.5 bg-teal-700 hover:bg-teal-800 text-white text-xs font-bold rounded-lg shadow transition disabled:opacity-50"
        >
          {qrGenerating ? 'Generating Signed Token...' : 'Generate New Verification QR'}
        </button>
      </div>

      <div className="bg-slate-900 text-white p-6 rounded-2xl border border-slate-800 flex flex-col items-center justify-center text-center space-y-4">
        <div>
          <h4 className="font-bold text-sm text-teal-400 mb-1">Live Ephemeral Verification QR</h4>
          <p className="text-[11px] text-slate-400 max-w-xs">
            Single-use token valid for {qrDuration} minutes. Contains zero personal data.
          </p>
        </div>

        {generatedQR && (
          <>
            <div className="p-5 bg-white rounded-2xl shadow-xl">
              <QRCodeSVG value={generatedQR.verify_url} size={220} level="M" />
            </div>

            <div className="w-full max-w-sm space-y-2 text-xs">
              <div className="p-2.5 bg-slate-950 rounded-lg border border-slate-800 font-mono text-[11px] text-teal-300 truncate">
                {generatedQR.verify_url}
              </div>
              <div className="flex items-center justify-center space-x-2">
                <button
                  type="button"
                  onClick={handleCopyUrl}
                  className="inline-flex items-center space-x-1.5 px-3 py-1.5 rounded-lg bg-slate-800 hover:bg-slate-700 text-slate-200 text-xs font-semibold transition"
                >
                  {copiedUrl ? <Check className="w-3.5 h-3.5 text-emerald-400" /> : <Copy className="w-3.5 h-3.5" />}
                  <span>{copiedUrl ? 'Copied URL' : 'Copy Verify URL'}</span>
                </button>
                <Link
                  href={`/verify?token=${encodeURIComponent(generatedQR.token)}`}
                  className="inline-flex items-center space-x-1.5 px-3 py-1.5 rounded-lg bg-teal-600 hover:bg-teal-500 text-white text-xs font-semibold transition"
                >
                  <ExternalLink className="w-3.5 h-3.5" />
                  <span>Test Verifier</span>
                </Link>
              </div>
              <p className="text-[10px] text-slate-400">
                Expires: {new Date(generatedQR.expires_at).toLocaleString()}
              </p>
            </div>
          </>
        )}
      </div>
    </div>
  );
}
