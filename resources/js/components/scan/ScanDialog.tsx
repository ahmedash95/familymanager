import { Loader2, Plus, RefreshCw, ScanLine, Settings, Trash2, TriangleAlert, Upload } from 'lucide-react';
import { useCallback, useEffect, useRef, useState, type ReactNode } from 'react';
import { Button } from '@/components/ui/button';
import { Dialog } from '@/components/ui/dialog';
import { api, errorMessage } from '@/lib/api';
import type { PrinterCheck, PrinterSettings, Scan, ScanProblem, ScanSource } from '@/types';
import { PrinterSettingsForm } from './PrinterSettingsForm';
import { ScanOptions } from './ScanOptions';

interface ScanDialogProps {
    profileId?: number;
    entityId?: number;
    onReady: (scan: Scan) => void;
    onClose: () => void;
    onUploadInstead: () => void;
}

type View = 'checking' | 'options' | 'working' | 'review' | 'problem' | 'settings';

/** What Retry should do again. */
type Step = { kind: 'check' } | { kind: 'scan'; source: ScanSource; replace?: number } | { kind: 'read' };

const DEFAULT_SETTINGS: PrinterSettings = { id: 0, url: '', source: 'flatbed', color_mode: 'color', resolution: 300 };
const WORKING = ['connecting', 'scanning', 'reading', 'suggesting'];

const STEPS = [
    { status: 'connecting', label: 'Connecting to the printer' },
    { status: 'scanning', label: 'Scanning' },
    { status: 'reading', label: 'Reading the text' },
    { status: 'suggesting', label: 'Suggesting details' },
];

/** Mount it to start a scan. It calls onReady once the form can be filled in. */
export function ScanDialog({ profileId, entityId, onReady, onClose, onUploadInstead }: ScanDialogProps) {
    const [view, setView] = useState<View>('checking');
    const [settings, setSettings] = useState(DEFAULT_SETTINGS);
    const [scan, setScan] = useState<Scan | null>(null);
    const [problem, setProblem] = useState<ScanProblem | null>(null);
    const [step, setStep] = useState<Step>({ kind: 'check' });
    const [closing, setClosing] = useState(false);
    const settingsLoaded = useRef(false);
    const closed = useRef(false);

    const pages = scan?.pages ?? [];

    function showProblem(next: ScanProblem) {
        if (closed.current) return;
        setProblem(next);
        setView(next.code === 'not_configured' ? 'settings' : 'problem');
    }

    function showScan(next: Scan) {
        if (closed.current) return;
        setScan(next);
        if (WORKING.includes(next.status)) setView('working');
        else if (next.error) showProblem(next.error);
        else if (next.status === 'ready') onReady(next);
        else setView('review');
    }

    async function check() {
        setStep({ kind: 'check' });
        setView('checking');
        try {
            const { data } = await api<PrinterCheck>('GET', '/printer/status');
            if (closed.current) return;
            if (data.settings && !settingsLoaded.current) {
                settingsLoaded.current = true;
                setSettings(data.settings);
            }
            if (data.ok) setView('options');
            else showProblem({ code: data.code || 'failed', message: data.message || 'Something went wrong.' });
        } catch (err) {
            showProblem({ code: 'app', message: errorMessage(err) });
        }
    }

    async function send(next: Step, request: () => ReturnType<typeof api<Scan>>) {
        setStep(next);
        setView('working');
        try {
            const res = await request();
            if (res.ok) {
                showScan(res.data);
            } else {
                showProblem(res.data.error ?? { code: 'failed', message: 'The scan could not be started.' });
            }
        } catch (err) {
            showProblem({ code: 'app', message: errorMessage(err) });
        }
    }

    function scanPage(source: ScanSource, replace?: number) {
        setSettings((s) => ({ ...s, source }));
        // Keep the old status off the progress list while the request is on its way.
        setScan((s) => s && { ...s, status: 'connecting', error: null });
        return send({ kind: 'scan', source, replace }, () =>
            scan
                ? api<Scan>('POST', `/scans/${scan.id}/pages`, { source, replace_page_id: replace ?? null })
                : api<Scan>('POST', '/scans', {
                      profile_id: profileId ?? null,
                      document_entity_id: entityId ?? null,
                      source,
                      color_mode: settings.color_mode,
                      resolution: settings.resolution,
                  }),
        );
    }

    function read() {
        if (!scan) return;
        setScan({ ...scan, status: 'reading', error: null });
        return send({ kind: 'read' }, () => api<Scan>('PATCH', `/scans/${scan.id}`, {}));
    }

    function retry() {
        if (step.kind === 'scan') return scanPage(step.source, step.replace);
        if (step.kind === 'read') return read();
        return check();
    }

    async function removePage(pageId: number) {
        if (!scan) return;
        try {
            const res = await api<Scan>('DELETE', `/scans/${scan.id}/pages/${pageId}`);
            if (res.ok) showScan(res.data);
        } catch (err) {
            showProblem({ code: 'app', message: errorMessage(err) });
        }
    }

    const discard = useCallback(
        async (then: () => void) => {
            if (closed.current) return;
            if (scan && scan.pages.length > 0 && !confirm('Discard the scanned pages?')) return;
            closed.current = true;
            setClosing(true);
            // Pages that can't be deleted now are removed after a day.
            if (scan) await api('DELETE', `/scans/${scan.id}`).catch(() => null);
            then();
        },
        [scan],
    );

    const requestClose = useCallback(() => void discard(onClose), [discard, onClose]);

    useEffect(() => {
        closed.current = false;
        void check();
        return () => {
            closed.current = true;
        };
        // Runs once: mounting the dialog is what starts the check.
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, []);

    const scanId = scan?.id;
    const polling = view === 'working' && scan !== null;
    useEffect(() => {
        if (!polling) return;
        let timer: ReturnType<typeof setTimeout>;
        let stopped = false;
        const poll = async () => {
            try {
                const res = await api<Scan>('GET', `/scans/${scanId}`);
                if (stopped) return;
                if (res.ok) showScan(res.data);
                else showProblem({ code: 'failed', message: 'This scan is no longer available.' });
                if (!res.ok || !WORKING.includes(res.data.status)) return;
            } catch {
                // The scan carries on without us, so keep asking.
            }
            if (!stopped) timer = setTimeout(poll, 800);
        };
        timer = setTimeout(poll, 500);
        return () => {
            stopped = true;
            clearTimeout(timer);
        };
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [polling, scanId, step]);

    const titles: Record<View, string> = {
        checking: 'Scan document',
        options: 'Scan document',
        working: 'Scanning document',
        review: 'Check the pages',
        problem: 'Scan document',
        settings: 'Printer settings',
    };

    return (
        <Dialog open onClose={requestClose} title={titles[view]} className={view === 'review' ? 'max-w-2xl' : ''}>
            {closing ? (
                <Waiting>Cancelling...</Waiting>
            ) : view === 'checking' ? (
                <Waiting>Looking for the printer...</Waiting>
            ) : view === 'settings' ? (
                <>
                    {problem?.code === 'not_configured' && (
                        <p className="mb-4 text-sm text-slate-600">{problem.message}</p>
                    )}
                    <PrinterSettingsForm
                        settings={settings}
                        onSaved={(saved) => {
                            setSettings(saved);
                            void (step.kind === 'scan' ? scanPage(saved.source, step.replace) : retry());
                        }}
                        onCancel={
                            problem && problem.code !== 'not_configured'
                                ? () => setView('problem')
                                : problem
                                  ? requestClose
                                  : () => setView('options')
                        }
                    />
                </>
            ) : view === 'options' ? (
                <div className="space-y-5">
                    <p className="text-sm text-slate-600">
                        {settings.source === 'feeder'
                            ? 'Put all pages in the document feeder.'
                            : 'Place the page face down on the glass and close the lid.'}
                    </p>
                    <ScanOptions
                        value={settings}
                        onChange={(options) => setSettings({ ...settings, ...options })}
                        idPrefix="scan"
                    />
                    <div className="flex flex-wrap items-center justify-between gap-2">
                        <Button
                            variant="ghost"
                            onClick={() => {
                                setProblem(null);
                                setView('settings');
                            }}
                        >
                            <Settings className="h-4 w-4" />
                            Printer settings
                        </Button>
                        <div className="flex gap-2">
                            <Button variant="outline" onClick={requestClose}>
                                Cancel
                            </Button>
                            <Button variant="primary" onClick={() => void scanPage(settings.source)}>
                                <ScanLine className="h-4 w-4" />
                                Start scan
                            </Button>
                        </div>
                    </div>
                </div>
            ) : view === 'working' ? (
                <div className="space-y-5">
                    <Progress status={scan?.status ?? 'connecting'} detail={progressDetail(scan)} />
                    <div className="flex justify-end">
                        <Button variant="outline" onClick={requestClose}>
                            Cancel
                        </Button>
                    </div>
                </div>
            ) : view === 'problem' ? (
                <div className="space-y-5">
                    <div role="alert" className="flex gap-3 rounded-lg border border-amber-200 bg-amber-50 p-4">
                        <TriangleAlert className="mt-0.5 h-5 w-5 shrink-0 text-amber-600" />
                        <div className="space-y-1 text-sm text-slate-800">
                            <p>{problem?.message}</p>
                            {pages.length > 0 && (
                                <p className="text-slate-600">
                                    {pages.length === 1 ? 'The page' : `The ${pages.length} pages`} already scanned{' '}
                                    {pages.length === 1 ? 'is' : 'are'} kept.
                                </p>
                            )}
                        </div>
                    </div>
                    <div className="flex flex-wrap justify-end gap-2">
                        <Button variant="ghost" onClick={() => void discard(onUploadInstead)}>
                            <Upload className="h-4 w-4" />
                            Upload a file instead
                        </Button>
                        <Button variant="outline" onClick={() => setView('settings')}>
                            <Settings className="h-4 w-4" />
                            Printer settings
                        </Button>
                        {problem?.code === 'feeder_empty' && (
                            <Button variant="outline" onClick={() => void scanPage('flatbed')}>
                                Use flatbed
                            </Button>
                        )}
                        {pages.length > 0 && (
                            <Button variant="outline" onClick={() => setView('review')}>
                                Continue with {pages.length} {pages.length === 1 ? 'page' : 'pages'}
                            </Button>
                        )}
                        <Button variant="primary" onClick={() => void retry()}>
                            <RefreshCw className="h-4 w-4" />
                            Retry
                        </Button>
                    </div>
                </div>
            ) : (
                <div className="space-y-5">
                    {pages.length === 0 ? (
                        <p className="text-sm text-slate-600">There are no pages left. Scan one to continue.</p>
                    ) : (
                        <ol className="grid grid-cols-2 gap-4 sm:grid-cols-3">
                            {pages.map((page, i) => {
                                const url = `/scans/${scan?.id}/pages/${page.id}?v=${encodeURIComponent(page.updated_at)}`;
                                return (
                                    <li key={page.id} className="space-y-2">
                                        <a
                                            href={url}
                                            target="_blank"
                                            rel="noreferrer"
                                            className="block overflow-hidden rounded-lg border border-slate-200 bg-slate-100 hover:border-blue-400"
                                        >
                                            <img
                                                src={url}
                                                alt={`Page ${i + 1}`}
                                                className="aspect-[1/1.414] w-full object-contain"
                                            />
                                        </a>
                                        <div className="flex items-center justify-between text-xs text-slate-500">
                                            <span>Page {i + 1}</span>
                                            <span className="flex">
                                                <Button
                                                    variant="ghost"
                                                    size="icon"
                                                    title={`Scan page ${i + 1} again on the flatbed`}
                                                    aria-label={`Scan page ${i + 1} again on the flatbed`}
                                                    onClick={() => void scanPage('flatbed', page.id)}
                                                >
                                                    <RefreshCw className="h-3.5 w-3.5" />
                                                </Button>
                                                <Button
                                                    variant="ghost"
                                                    size="icon"
                                                    title={`Remove page ${i + 1}`}
                                                    aria-label={`Remove page ${i + 1}`}
                                                    onClick={() => void removePage(page.id)}
                                                >
                                                    <Trash2 className="h-3.5 w-3.5" />
                                                </Button>
                                            </span>
                                        </div>
                                    </li>
                                );
                            })}
                        </ol>
                    )}
                    <div className="flex flex-wrap justify-end gap-2">
                        <Button variant="ghost" onClick={requestClose}>
                            Cancel
                        </Button>
                        <Button variant="outline" onClick={() => void scanPage(settings.source)}>
                            <Plus className="h-4 w-4" />
                            {settings.source === 'feeder' ? 'Add pages from feeder' : 'Add another page'}
                        </Button>
                        <Button variant="primary" disabled={pages.length === 0} onClick={() => void read()}>
                            Continue
                        </Button>
                    </div>
                </div>
            )}
        </Dialog>
    );
}

function progressDetail(scan: Scan | null): string | null {
    if (!scan) return null;
    if (scan.status === 'scanning' && scan.pages.length > 0) {
        return `${scan.pages.length} ${scan.pages.length === 1 ? 'page' : 'pages'} so far`;
    }
    return scan.progress;
}

function Waiting({ children }: { children: ReactNode }) {
    return (
        <p role="status" className="flex items-center justify-center gap-2 py-8 text-sm text-slate-600">
            <Loader2 className="h-4 w-4 animate-spin text-blue-600" />
            {children}
        </p>
    );
}

function Progress({ status, detail }: { status: string; detail: string | null }) {
    // Reading starts after the pages were checked, so the two halves are shown apart.
    const steps = ['reading', 'suggesting'].includes(status) ? STEPS.slice(2) : STEPS.slice(0, 2);
    const current = steps.findIndex((s) => s.status === status);
    return (
        <ol aria-live="polite" className="space-y-3 py-2">
            {steps.map((s, i) => (
                <li
                    key={s.status}
                    aria-current={i === current ? 'step' : undefined}
                    className={`flex items-center gap-3 text-sm ${i === current ? 'font-medium text-slate-900' : 'text-slate-400'}`}
                >
                    {i === current ? (
                        <Loader2 className="h-4 w-4 animate-spin text-blue-600" />
                    ) : (
                        <span
                            className={`mx-1 h-2 w-2 rounded-full ${i < current ? 'bg-emerald-500' : 'bg-slate-300'}`}
                        />
                    )}
                    {s.label}
                    {i === current && detail && <span className="font-normal text-slate-500">{detail}</span>}
                </li>
            ))}
        </ol>
    );
}
