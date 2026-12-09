import React from 'react';
import { AuditEvent } from '@/lib/api';

interface AuditTabProps {
  auditEvents: AuditEvent[];
}

export default function AuditTab({ auditEvents }: AuditTabProps) {
  return (
    <div className="bg-white rounded-2xl border border-slate-200 shadow-sm overflow-hidden">
      <div className="overflow-x-auto">
        <table className="w-full text-left text-xs text-slate-600">
          <thead className="bg-slate-50 text-[10px] text-slate-400 uppercase tracking-wider border-b border-slate-100">
            <tr>
              <th className="py-3 px-4 font-bold">Timestamp</th>
              <th className="py-3 px-4 font-bold">Actor Type</th>
              <th className="py-3 px-4 font-bold">Action</th>
              <th className="py-3 px-4 font-bold">Resource</th>
              <th className="py-3 px-4 font-bold">Result</th>
              <th className="py-3 px-4 font-bold">Client IP</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-100 font-mono">
            {auditEvents.map((ev) => (
              <tr key={ev.event_id} className="hover:bg-slate-50/80 transition text-[11px]">
                <td className="py-3 px-4 text-slate-500">{new Date(ev.created_at).toLocaleString()}</td>
                <td className="py-3 px-4 font-bold text-slate-800">{ev.actor_type}</td>
                <td className="py-3 px-4 text-teal-800 font-bold">{ev.action}</td>
                <td className="py-3 px-4 text-slate-600">{ev.resource_type}: {ev.resource_id}</td>
                <td className="py-3 px-4">
                  <span
                    className={`px-2 py-0.5 rounded font-semibold text-[10px] ${
                      ev.result === 'SUCCESS' ? 'bg-emerald-100 text-emerald-800' : 'bg-rose-100 text-rose-800'
                    }`}
                  >
                    {ev.result}
                  </span>
                </td>
                <td className="py-3 px-4 text-slate-400">{ev.ip_address || '127.0.0.1'}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
