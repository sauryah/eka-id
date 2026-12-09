import React from 'react';
import { Shield, Plus, CheckCircle2 } from 'lucide-react';
import DigitalEkaCard from '@/components/DigitalEkaCard';
import { Identity, Profile } from '@/lib/api';
import { formatVerificationLevel } from '@/lib/utils';

interface IdentityOverviewTabProps {
  identity: Identity;
  profile: Profile;
  qrUrl?: string;
  onRequestAmendment: () => void;
}

export default function IdentityOverviewTab({
  identity,
  profile,
  qrUrl,
  onRequestAmendment,
}: IdentityOverviewTabProps) {
  return (
    <div className="grid grid-cols-1 lg:grid-cols-3 gap-8">
      <div className="lg:col-span-2 space-y-6">
        <div className="bg-white p-6 rounded-2xl border border-slate-200 shadow-sm space-y-5">
          <div className="flex items-center justify-between">
            <h3 className="font-bold text-slate-900 text-base flex items-center space-x-2">
              <Shield className="w-5 h-5 text-teal-700" />
              <span>Identity Attributes</span>
            </h3>
            <button
              onClick={onRequestAmendment}
              className="inline-flex items-center space-x-1.5 px-3 py-1.5 rounded-lg bg-teal-50 border border-teal-200 text-teal-800 hover:bg-teal-100 text-xs font-semibold transition"
            >
              <Plus className="w-3.5 h-3.5" />
              <span>Request Profile Amendment</span>
            </button>
          </div>

          <div className="grid grid-cols-1 sm:grid-cols-2 gap-4 text-xs">
            <div className="p-3.5 rounded-xl bg-slate-50 border border-slate-100">
              <span className="text-slate-400 uppercase tracking-wider font-semibold text-[10px]">Legal Name</span>
              <p className="text-sm font-bold text-slate-900 mt-1">{profile.legal_name}</p>
            </div>
            <div className="p-3.5 rounded-xl bg-slate-50 border border-slate-100">
              <span className="text-slate-400 uppercase tracking-wider font-semibold text-[10px]">Date of Birth</span>
              <p className="text-sm font-bold text-slate-900 mt-1">{profile.date_of_birth}</p>
            </div>
            <div className="p-3.5 rounded-xl bg-slate-50 border border-slate-100">
              <span className="text-slate-400 uppercase tracking-wider font-semibold text-[10px]">Primary Email</span>
              <p className="text-sm font-bold text-slate-900 mt-1">{profile.email}</p>
            </div>
            <div className="p-3.5 rounded-xl bg-slate-50 border border-slate-100">
              <span className="text-slate-400 uppercase tracking-wider font-semibold text-[10px]">Registered Phone</span>
              <p className="text-sm font-bold text-slate-900 mt-1">{profile.phone || 'Not provided'}</p>
            </div>
            <div className="sm:col-span-2 p-3.5 rounded-xl bg-slate-50 border border-slate-100">
              <span className="text-slate-400 uppercase tracking-wider font-semibold text-[10px]">Residential Address</span>
              <p className="text-sm font-bold text-slate-900 mt-1">
                {profile.address_line1
                  ? `${profile.address_line1}, ${profile.city}, ${profile.state} - ${profile.postal_code}, ${profile.country}`
                  : 'Not provided'}
              </p>
            </div>
          </div>
        </div>

        <div className="bg-white p-6 rounded-2xl border border-slate-200 shadow-sm space-y-3">
          <h3 className="font-bold text-slate-900 text-base">
            Verification Level: {formatVerificationLevel(identity.verification_level)}
          </h3>
          <p className="text-xs text-slate-600 leading-relaxed">
            Your email and telephone contact credentials have been verified through OTP challenge.
            To upgrade to Tier 2 (Corporate Verified) or Tier 3 (Enhanced Verification), request a credential from an authorized organization.
          </p>
          <div className="flex items-center space-x-2 pt-2 text-xs font-semibold text-teal-700">
            <CheckCircle2 className="w-4 h-4" />
            <span>Verified since {identity.verified_at ? new Date(identity.verified_at).toLocaleDateString() : 'Activation'}</span>
          </div>
        </div>
      </div>

      <div>
        <DigitalEkaCard identity={identity} profile={profile} qrUrl={qrUrl} />
      </div>
    </div>
  );
}
