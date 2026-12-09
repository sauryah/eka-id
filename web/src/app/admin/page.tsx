'use client';

import React, { useEffect, useState, useCallback } from 'react';
import {
  ShieldAlert, Users, AlertTriangle, FileText, CheckCircle2,
  RefreshCw, Lock, Database, FileCheck
} from 'lucide-react';
import {
  adminListIdentities, adminUpdateStatus, adminListDuplicates,
  adminResolveDuplicate, adminListAudit, adminListAmendments, adminReviewAmendment,
  loginUser, Identity, AuditEvent, AmendmentRequest, DuplicateFlag
} from '@/lib/api';
import { useAuth } from '@/context/AuthContext';
import IdentitiesTab from '@/components/admin/IdentitiesTab';
import AmendmentsTab from '@/components/admin/AmendmentsTab';
import DuplicatesTab from '@/components/admin/DuplicatesTab';
import AuditTab from '@/components/admin/AuditTab';
import DbSettingsModal from '@/components/admin/DbSettingsModal';
import RejectAmendmentModal from '@/components/admin/RejectAmendmentModal';

export default function AdminPage() {
  const [activeTab, setActiveTab] = useState<'identities' | 'duplicates' | 'amendments' | 'audit'>('identities');
  const [loading, setLoading] = useState(true);
  const [identities, setIdentities] = useState<Identity[]>([]);
  const [duplicates, setDuplicates] = useState<DuplicateFlag[]>([]);
  const [auditEvents, setAuditEvents] = useState<AuditEvent[]>([]);
  const [amendments, setAmendments] = useState<AmendmentRequest[]>([]);
  const [searchTerm, setSearchTerm] = useState('');
  const [actionSuccess, setActionSuccess] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [needsAdminAuth, setNeedsAdminAuth] = useState(false);
  const [adminEmail, setAdminEmail] = useState('admin@eka.dev');
  const [adminPassword, setAdminPassword] = useState('');
  const { token, user, isLoading: authLoading, login } = useAuth();

  const [rejectingAmendId, setRejectingAmendId] = useState<string | null>(null);
  const [rejectionReason, setRejectionReason] = useState('');
  const [showDbModal, setShowDbModal] = useState(false);

  const loadAdminDataWithToken = useCallback(async (authToken: string) => {
    setLoading(true);
    setError(null);
    setNeedsAdminAuth(false);
    try {
      const [idRes, dupRes, audRes, amendRes] = await Promise.allSettled([
        adminListIdentities(authToken),
        adminListDuplicates(authToken),
        adminListAudit(authToken),
        adminListAmendments(authToken),
      ]);

      let hasSuccess = false;
      if (idRes.status === 'fulfilled') {
        setIdentities(idRes.value.identities || []);
        hasSuccess = true;
      }
      if (dupRes.status === 'fulfilled') {
        setDuplicates(dupRes.value || []);
        hasSuccess = true;
      }
      if (audRes.status === 'fulfilled') {
        setAuditEvents(audRes.value.events || []);
        hasSuccess = true;
      }
      if (amendRes.status === 'fulfilled') {
        setAmendments(amendRes.value.amendments || []);
        hasSuccess = true;
      }

      if (!hasSuccess) {
        setNeedsAdminAuth(true);
        setError('Administrator authentication required. Please sign in with an admin account.');
      }
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : 'Failed to load administrative console data.');
    } finally {
      setLoading(false);
    }
  }, []);

  const loadAdminData = useCallback(async () => {
    if (!token || user?.role !== 'SYSTEM_ADMIN') {
      setNeedsAdminAuth(true);
      setLoading(false);
      return;
    }
    await loadAdminDataWithToken(token);
  }, [token, user, loadAdminDataWithToken]);

  useEffect(() => {
    if (!authLoading) {
      loadAdminData();
    }
  }, [authLoading, loadAdminData]);

  const handleAdminLoginSubmit = async (e?: React.FormEvent) => {
    if (e) e.preventDefault();
    setLoading(true);
    setError(null);
    try {
      const res = await loginUser(adminEmail, adminPassword || 'Password123!');
      if (res.user.role !== 'SYSTEM_ADMIN') {
        throw new Error('Account does not possess SYSTEM_ADMIN role privileges.');
      }
      login(res.token, res.user);
      setNeedsAdminAuth(false);
      setActionSuccess('Authenticated as System Administrator');
      setTimeout(() => setActionSuccess(null), 3000);
      await loadAdminDataWithToken(res.token);
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : 'Failed to authenticate as System Admin.');
    } finally {
      setLoading(false);
    }
  };

  const handleStatusChange = async (identityId: string, newStatus: string) => {
    if (!token) return;
    try {
      await adminUpdateStatus(token, identityId, newStatus);
      setActionSuccess(`Identity status updated to ${newStatus}`);
      await loadAdminData();
      setTimeout(() => setActionSuccess(null), 3000);
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : 'Failed to change status');
    }
  };

  const handleResolveDuplicate = async (flagId: string, status: string) => {
    if (!token) return;
    try {
      await adminResolveDuplicate(token, flagId, status);
      setActionSuccess(`Duplicate conflict resolved: ${status}`);
      await loadAdminData();
      setTimeout(() => setActionSuccess(null), 3000);
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : 'Failed to resolve duplicate flag');
    }
  };

  const handleSuspendAndResolve = async (flagId: string, suspectedId: string) => {
    if (!token) return;
    try {
      if (suspectedId) {
        await adminUpdateStatus(token, suspectedId, 'SUSPENDED');
      }
      await adminResolveDuplicate(token, flagId, 'RESOLVED_DUPLICATE');
      setActionSuccess('Suspected duplicate suspended and conflict confirmed.');
      await loadAdminData();
      setTimeout(() => setActionSuccess(null), 4000);
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : 'Failed to suspend duplicate identity');
    }
  };

  const handleReviewAmendment = async (amendmentId: string, approved: boolean, reason?: string) => {
    if (!token) return;
    try {
      await adminReviewAmendment(token, amendmentId, approved, reason);
      setActionSuccess(approved ? 'Amendment APPROVED: Profile updated & credential re-minted.' : 'Amendment REJECTED.');
      setRejectingAmendId(null);
      setRejectionReason('');
      await loadAdminData();
      setTimeout(() => setActionSuccess(null), 4000);
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : 'Failed to review amendment');
    }
  };

  const pendingAmendmentsCount = amendments.filter((a) => a.status === 'PENDING_REVIEW').length;

  return (
    <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-10">
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4 mb-8">
        <div>
          <div className="inline-flex items-center space-x-2 px-3 py-1 rounded-full bg-slate-900 text-teal-400 text-xs font-semibold uppercase tracking-wider mb-2">
            <Lock className="w-3.5 h-3.5" />
            <span>Elevated Administration</span>
          </div>
          <h1 className="text-2xl sm:text-3xl font-extrabold text-slate-900 tracking-tight">
            System Admin Console
          </h1>
          <p className="text-xs text-slate-500 mt-1">
            Global identity governance, duplicate heuristics review, and immutable audit logs.
          </p>
        </div>

        <div className="flex items-center space-x-2">
          <button
            onClick={() => setShowDbModal(true)}
            className="flex items-center space-x-2 px-3.5 py-2 bg-slate-900 hover:bg-slate-800 rounded-lg text-xs font-semibold text-white shadow-sm transition"
          >
            <Database className="w-3.5 h-3.5 text-teal-400" />
            <span>Database Settings</span>
          </button>

          <button
            onClick={loadAdminData}
            className="flex items-center space-x-2 px-3.5 py-2 bg-white border border-slate-300 hover:bg-slate-50 rounded-lg text-xs font-semibold text-slate-700 shadow-sm transition"
          >
            <RefreshCw className="w-3.5 h-3.5" />
            <span>Refresh Records</span>
          </button>
        </div>
      </div>

      {needsAdminAuth && (
        <div className="mb-6 p-6 rounded-2xl bg-amber-50/80 border border-amber-200 text-amber-950 text-xs shadow-sm">
          <div className="flex items-center space-x-2 mb-2 font-bold text-sm text-amber-900">
            <ShieldAlert className="w-5 h-5 text-amber-700 flex-shrink-0" />
            <span>Elevated Administrator Authentication Required</span>
          </div>
          <p className="text-amber-800 mb-4 leading-relaxed">
            This console provides privileged governance access. Please enter administrator credentials.
          </p>
          <form onSubmit={handleAdminLoginSubmit} className="flex flex-col sm:flex-row items-center gap-3">
            <input
              type="email"
              required
              placeholder="admin@eka.dev"
              value={adminEmail}
              onChange={(e) => setAdminEmail(e.target.value)}
              className="w-full sm:w-64 px-3 py-2 text-xs border border-amber-300 rounded-lg bg-white focus:outline-none focus:ring-2 focus:ring-amber-500"
            />
            <input
              type="password"
              required
              placeholder="••••••••••••"
              value={adminPassword}
              onChange={(e) => setAdminPassword(e.target.value)}
              className="w-full sm:w-48 px-3 py-2 text-xs border border-amber-300 rounded-lg bg-white focus:outline-none focus:ring-2 focus:ring-amber-500"
            />
            <button
              type="submit"
              disabled={loading}
              className="w-full sm:w-auto px-4 py-2 bg-slate-900 hover:bg-slate-800 text-white font-semibold rounded-lg shadow-sm transition text-xs whitespace-nowrap"
            >
              {loading ? 'Authenticating...' : 'Sign In as Admin'}
            </button>
            <button
              type="button"
              onClick={() => {
                setAdminEmail('admin@eka.dev');
                setAdminPassword('Password123!');
              }}
              className="text-xs text-amber-800 hover:text-amber-950 underline whitespace-nowrap"
            >
              Fill Demo Admin
            </button>
          </form>
        </div>
      )}

      {actionSuccess && (
        <div className="mb-6 p-3.5 rounded-xl bg-emerald-50 border border-emerald-200 text-emerald-800 text-xs font-semibold flex items-center space-x-2">
          <CheckCircle2 className="w-4 h-4" />
          <span>{actionSuccess}</span>
        </div>
      )}

      {error && !needsAdminAuth && (
        <div className="mb-6 p-3.5 rounded-xl bg-rose-50 border border-rose-200 text-rose-800 text-xs">
          {error}
        </div>
      )}

      <div className="grid grid-cols-1 sm:grid-cols-4 gap-4 mb-8">
        <div className="bg-white p-5 rounded-2xl border border-slate-200 shadow-sm">
          <p className="text-[10px] text-slate-400 uppercase font-bold tracking-wider">Total Identities</p>
          <p className="text-2xl font-extrabold text-slate-900 mt-1">{identities.length}</p>
        </div>
        <div className="bg-white p-5 rounded-2xl border border-slate-200 shadow-sm">
          <p className="text-[10px] text-slate-400 uppercase font-bold tracking-wider">Pending Amendments</p>
          <p className="text-2xl font-extrabold text-teal-700 mt-1">{pendingAmendmentsCount}</p>
        </div>
        <div className="bg-white p-5 rounded-2xl border border-slate-200 shadow-sm">
          <p className="text-[10px] text-slate-400 uppercase font-bold tracking-wider">Duplicate Suspects</p>
          <p className="text-2xl font-extrabold text-amber-600 mt-1">{duplicates.length}</p>
        </div>
        <div className="bg-white p-5 rounded-2xl border border-slate-200 shadow-sm">
          <p className="text-[10px] text-slate-400 uppercase font-bold tracking-wider">Audit Log Records</p>
          <p className="text-2xl font-extrabold text-slate-700 mt-1">{auditEvents.length}</p>
        </div>
      </div>

      <div className="flex space-x-2 border-b border-slate-200 pb-2 mb-6 overflow-x-auto">
        {[
          { id: 'identities', label: `Identities (${identities.length})`, icon: Users },
          { id: 'amendments', label: `Identity Amendments (${pendingAmendmentsCount} Pending)`, icon: FileCheck },
          { id: 'duplicates', label: `Duplicate Queue (${duplicates.length})`, icon: AlertTriangle },
          { id: 'audit', label: `Audit Log (${auditEvents.length})`, icon: FileText },
        ].map((tab) => {
          const Icon = tab.icon;
          const isActive = activeTab === tab.id;
          return (
            <button
              key={tab.id}
              onClick={() => setActiveTab(tab.id as 'identities' | 'duplicates' | 'amendments' | 'audit')}
              className={`flex items-center space-x-2 px-4 py-2 rounded-lg text-xs font-semibold whitespace-nowrap transition ${
                isActive
                  ? 'bg-slate-900 text-white shadow-sm'
                  : 'text-slate-600 hover:text-slate-900 hover:bg-slate-100'
              }`}
            >
              <Icon className="w-4 h-4" />
              <span>{tab.label}</span>
            </button>
          );
        })}
      </div>

      {activeTab === 'identities' && (
        <IdentitiesTab
          identities={identities}
          searchTerm={searchTerm}
          onSearchChange={setSearchTerm}
          onStatusChange={handleStatusChange}
        />
      )}

      {activeTab === 'amendments' && (
        <AmendmentsTab
          amendments={amendments}
          onApprove={(id) => handleReviewAmendment(id, true)}
          onStartReject={(id) => {
            setRejectingAmendId(id);
            setRejectionReason('');
          }}
        />
      )}

      {activeTab === 'duplicates' && (
        <DuplicatesTab
          duplicates={duplicates}
          onResolve={handleResolveDuplicate}
          onSuspendAndResolve={handleSuspendAndResolve}
        />
      )}

      {activeTab === 'audit' && <AuditTab auditEvents={auditEvents} />}

      <DbSettingsModal
        isOpen={showDbModal}
        onClose={() => setShowDbModal(false)}
        onSaved={loadAdminData}
      />

      <RejectAmendmentModal
        amendmentId={rejectingAmendId}
        reason={rejectionReason}
        onReasonChange={setRejectionReason}
        onClose={() => setRejectingAmendId(null)}
        onConfirm={() => {
          if (rejectingAmendId) {
            handleReviewAmendment(rejectingAmendId, false, rejectionReason);
          }
        }}
      />
    </div>
  );
}
