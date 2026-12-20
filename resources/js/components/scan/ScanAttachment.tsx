import { FileText, Sparkles } from 'lucide-react';
import type { Scan } from '@/types';

/** Stands in for the file input when the form was opened from a scan. */
export function ScanAttachment({ scan, filled, error }: { scan: Scan; filled: boolean; error?: string }) {
    return (
        <div className="space-y-2">
            <div className="flex items-center justify-between gap-3 text-sm">
                <span className="flex items-center gap-2 font-medium text-slate-800">
                    <FileText className="h-4 w-4 text-slate-500" />
                    Scanned document, {scan.pages.length} {scan.pages.length === 1 ? 'page' : 'pages'}
                </span>
                <a
                    href={`/scans/${scan.id}/document`}
                    target="_blank"
                    rel="noreferrer"
                    className="text-xs font-medium text-blue-600 hover:underline"
                >
                    View PDF
                </a>
            </div>
            {filled && (
                <p className="flex items-center gap-1.5 text-xs text-violet-700">
                    <Sparkles className="h-3 w-3 shrink-0" />
                    The marked fields were filled in from the scan. Please check them before saving.
                </p>
            )}
            {scan.notice && <p className="text-xs text-slate-600">{scan.notice}</p>}
            {error && <p className="text-xs text-red-600">{error}</p>}
        </div>
    );
}
