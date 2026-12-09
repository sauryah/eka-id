import React, { useState } from 'react';
import { FileCode, X, Copy, Download } from 'lucide-react';
import { copyJsonToClipboard, downloadJsonFile } from '@/lib/utils';

interface JsonInspectorModalProps {
  title: string;
  data: unknown;
  filename: string;
  textColorClass?: string;
  copyLabel?: string;
  downloadLabel?: string;
  onClose: () => void;
}

export default function JsonInspectorModal({
  title,
  data,
  filename,
  textColorClass = 'text-teal-300',
  copyLabel = 'Copy JSON',
  downloadLabel = 'Download JSON',
  onClose,
}: JsonInspectorModalProps) {
  const [copied, setCopied] = useState(false);

  if (!data) return null;

  const handleCopy = async () => {
    await copyJsonToClipboard(data);
    setCopied(true);
    setTimeout(() => setCopied(false), 2000);
  };

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-900/60 backdrop-blur-sm">
      <div className="bg-white rounded-2xl max-w-2xl w-full p-6 shadow-2xl border border-slate-200 max-h-[90vh] flex flex-col">
        <div className="flex items-center justify-between pb-3 border-b border-slate-100">
          <div className="flex items-center space-x-2">
            <FileCode className="w-5 h-5 text-teal-700" />
            <h3 className="font-bold text-slate-900 text-base">{title}</h3>
          </div>
          <button
            onClick={onClose}
            className="p-1 rounded-lg hover:bg-slate-100 text-slate-400 hover:text-slate-600 transition"
          >
            <X className="w-5 h-5" />
          </button>
        </div>

        <div className={`my-4 p-4 rounded-xl bg-slate-950 ${textColorClass} font-mono text-xs overflow-y-auto flex-grow shadow-inner`}>
          <pre>{JSON.stringify(data, null, 2)}</pre>
        </div>

        <div className="pt-3 border-t border-slate-100 flex items-center justify-between">
          <div className="flex items-center space-x-2">
            <button
              onClick={handleCopy}
              className="flex items-center space-x-1.5 px-3 py-1.5 rounded-lg border border-slate-200 bg-slate-50 hover:bg-slate-100 text-slate-700 text-xs font-semibold transition"
            >
              <Copy className="w-3.5 h-3.5" />
              <span>{copied ? 'Copied!' : copyLabel}</span>
            </button>
            <button
              onClick={() => downloadJsonFile(data, filename)}
              className="flex items-center space-x-1.5 px-3 py-1.5 rounded-lg bg-teal-700 hover:bg-teal-800 text-white text-xs font-semibold shadow-sm transition"
            >
              <Download className="w-3.5 h-3.5" />
              <span>{downloadLabel}</span>
            </button>
          </div>

          <button
            onClick={onClose}
            className="px-4 py-1.5 rounded-lg text-slate-600 hover:bg-slate-100 text-xs font-semibold transition"
          >
            Close
          </button>
        </div>
      </div>
    </div>
  );
}
