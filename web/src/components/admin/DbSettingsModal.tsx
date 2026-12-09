import React, { useEffect, useState } from 'react';
import { Database, XCircle, CheckCircle2, AlertTriangle, RefreshCw } from 'lucide-react';
import { API_BASE } from '@/lib/api';

interface DbSettingsModalProps {
  isOpen: boolean;
  onClose: () => void;
  onSaved: () => void;
}

interface ReadinessInfo {
  status: string;
  features?: {
    storage?: string;
    rate_limiter?: string;
    search?: string;
    did_resolver?: string;
    w3c_vc?: string;
  };
}

export default function DbSettingsModal({ isOpen, onClose, onSaved }: DbSettingsModalProps) {
  const [loading, setLoading] = useState(false);
  const [readiness, setReadiness] = useState<ReadinessInfo | null>(null);
  const [error, setError] = useState<string | null>(null);

  const checkReadiness = async () => {
    setLoading(true);
    setError(null);
    try {
      const res = await fetch(`${API_BASE}/ready`);
      const data = await res.json();
      setReadiness(data);
    } catch {
      setError('Unable to reach API readiness endpoint.');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    if (isOpen) {
      checkReadiness();
    }
  }, [isOpen]);

  if (!isOpen) return null;

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-900/60 backdrop-blur-sm">
      <div className="bg-white rounded-2xl max-w-lg w-full p-6 shadow-2xl border border-slate-200">
        <div className="flex items-center justify-between pb-4 border-b border-slate-100">
          <div className="flex items-center space-x-2.5">
            <div className="w-9 h-9 rounded-xl bg-teal-50 border border-teal-200 flex items-center justify-center text-teal-700">
              <Database className="w-5 h-5" />
            </div>
            <div>
              <h3 className="text-base font-bold text-slate-900">Infrastructure & Storage Status</h3>
              <p className="text-xs text-slate-500">Live Docker service connectivity from /ready</p>
            </div>
          </div>
          <button
            onClick={onClose}
            className="p-1 rounded-lg hover:bg-slate-100 text-slate-400 hover:text-slate-600 transition"
          >
            <XCircle className="w-5 h-5" />
          </button>
        </div>

        <div className="mt-4 space-y-3 text-xs">
          {error ? (
            <div className="p-3 rounded-xl bg-rose-50 text-rose-800 border border-rose-200 font-semibold flex items-center space-x-2">
              <AlertTriangle className="w-4 h-4 flex-shrink-0" />
              <span>{error}</span>
            </div>
          ) : readiness ? (
            <div className="space-y-2">
              <div className="p-3 rounded-xl bg-emerald-50 text-emerald-800 border border-emerald-200 font-semibold flex items-center space-x-2">
                <CheckCircle2 className="w-4 h-4 flex-shrink-0" />
                <span>API Readiness: {readiness.status}</span>
              </div>
              <div className="grid grid-cols-1 sm:grid-cols-3 gap-2 pt-1">
                <div className="p-3 rounded-xl bg-slate-50 border border-slate-200">
                  <span className="text-[10px] uppercase font-bold text-slate-400 block">Database</span>
                  <span className="font-mono font-bold text-slate-900">{readiness.features?.storage || 'N/A'}</span>
                </div>
                <div className="p-3 rounded-xl bg-slate-50 border border-slate-200">
                  <span className="text-[10px] uppercase font-bold text-slate-400 block">Redis Cache</span>
                  <span className="font-mono font-bold text-slate-900">{readiness.features?.rate_limiter || 'N/A'}</span>
                </div>
                <div className="p-3 rounded-xl bg-slate-50 border border-slate-200">
                  <span className="text-[10px] uppercase font-bold text-slate-400 block">Search</span>
                  <span className="font-mono font-bold text-slate-900">{readiness.features?.search || 'N/A'}</span>
                </div>
              </div>
            </div>
          ) : null}

          <p className="text-[11px] text-slate-500 pt-1">
            Database, Redis, and Meilisearch settings are managed via <code>.env</code> and <code>docker-compose.yml</code>.
          </p>
        </div>

        <div className="mt-5 pt-3 border-t border-slate-100 flex items-center justify-end space-x-2">
          <button
            type="button"
            onClick={() => {
              checkReadiness();
              onSaved();
            }}
            disabled={loading}
            className="flex items-center space-x-1.5 px-4 py-2 bg-teal-700 hover:bg-teal-800 text-white text-xs font-semibold rounded-lg shadow-sm transition disabled:opacity-50"
          >
            <RefreshCw className={`w-3.5 h-3.5 ${loading ? 'animate-spin' : ''}`} />
            <span>Refresh Status</span>
          </button>
          <button
            type="button"
            onClick={onClose}
            className="px-3 py-1.5 text-xs text-slate-600 hover:bg-slate-100 rounded-lg transition"
          >
            Close
          </button>
        </div>
      </div>
    </div>
  );
}
