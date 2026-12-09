import React from 'react';
import { Search } from 'lucide-react';
import { Identity } from '@/lib/api';

interface IdentitiesTabProps {
  identities: Identity[];
  searchTerm: string;
  onSearchChange: (value: string) => void;
  onStatusChange: (identityId: string, newStatus: string) => void;
}

export default function IdentitiesTab({
  identities,
  searchTerm,
  onSearchChange,
  onStatusChange,
}: IdentitiesTabProps) {
  const filteredIdentities = identities.filter((id) =>
    id.eka_id?.toLowerCase().includes(searchTerm.toLowerCase())
  );

  return (
    <div className="bg-white rounded-2xl border border-slate-200 shadow-sm overflow-hidden">
      <div className="p-4 border-b border-slate-100 flex items-center justify-between">
        <div className="relative w-72">
          <Search className="w-4 h-4 text-slate-400 absolute left-3 top-2.5" />
          <input
            type="text"
            placeholder="Search EKA ID..."
            value={searchTerm}
            onChange={(e) => onSearchChange(e.target.value)}
            className="w-full pl-9 pr-3 py-1.5 text-xs border border-slate-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-slate-900"
          />
        </div>
        <span className="text-xs text-slate-400">Showing {filteredIdentities.length} records</span>
      </div>

      <div className="overflow-x-auto">
        <table className="w-full text-left text-xs text-slate-600">
          <thead className="bg-slate-50 text-[10px] text-slate-400 uppercase tracking-wider border-b border-slate-100">
            <tr>
              <th className="py-3 px-4 font-bold">Public EKA ID</th>
              <th className="py-3 px-4 font-bold">Status</th>
              <th className="py-3 px-4 font-bold">Verification Tier</th>
              <th className="py-3 px-4 font-bold">Created At</th>
              <th className="py-3 px-4 font-bold text-right">Actions</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-100">
            {filteredIdentities.map((id) => (
              <tr key={id.id} className="hover:bg-slate-50/80 transition">
                <td className="py-3.5 px-4 font-mono font-bold text-slate-900">{id.eka_id}</td>
                <td className="py-3.5 px-4">
                  <span
                    className={`px-2 py-0.5 rounded-full font-semibold text-[10px] ${
                      id.status === 'ACTIVE'
                        ? 'bg-emerald-100 text-emerald-800'
                        : 'bg-rose-100 text-rose-800'
                    }`}
                  >
                    {id.status}
                  </span>
                </td>
                <td className="py-3.5 px-4">{id.verification_level}</td>
                <td className="py-3.5 px-4">{new Date(id.created_at).toLocaleDateString()}</td>
                <td className="py-3.5 px-4 text-right space-x-2">
                  {id.status === 'ACTIVE' ? (
                    <button
                      onClick={() => onStatusChange(id.id, 'SUSPENDED')}
                      className="px-2.5 py-1 bg-rose-50 hover:bg-rose-100 text-rose-700 font-semibold rounded text-[11px] transition"
                    >
                      Suspend
                    </button>
                  ) : (
                    <button
                      onClick={() => onStatusChange(id.id, 'ACTIVE')}
                      className="px-2.5 py-1 bg-emerald-50 hover:bg-emerald-100 text-emerald-700 font-semibold rounded text-[11px] transition"
                    >
                      Restore
                    </button>
                  )}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
