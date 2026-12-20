import { useState, type FormEvent } from 'react';
import { Button } from '@/components/ui/button';
import { Input, Label } from '@/components/ui/input';
import { api, errorMessage } from '@/lib/api';
import type { PrinterCheck, PrinterSettings } from '@/types';
import { ScanOptions } from './ScanOptions';

interface PrinterSettingsFormProps {
    settings: PrinterSettings;
    onSaved: (settings: PrinterSettings) => void;
    onCancel?: () => void;
}

interface ValidationErrors {
    errors?: Record<string, string | string[]>;
}

function firstError(data: ValidationErrors): string {
    const first = Object.values(data.errors ?? {})[0];
    return (Array.isArray(first) ? first[0] : first) || 'Check the settings and try again.';
}

export function PrinterSettingsForm({ settings, onSaved, onCancel }: PrinterSettingsFormProps) {
    const [draft, setDraft] = useState(settings);
    const [busy, setBusy] = useState<'test' | 'save' | null>(null);
    const [result, setResult] = useState<{ ok: boolean; text: string } | null>(null);

    async function testConnection() {
        setBusy('test');
        setResult(null);
        try {
            const res = await api<PrinterCheck & ValidationErrors>('POST', '/printer/test', { url: draft.url });
            if (!res.ok) setResult({ ok: false, text: firstError(res.data) });
            else if (res.data.ok) setResult({ ok: true, text: `Connected to ${res.data.model || 'the scanner'}.` });
            else setResult({ ok: false, text: res.data.message || 'The test failed.' });
        } catch (err) {
            setResult({ ok: false, text: errorMessage(err) });
        }
        setBusy(null);
    }

    async function save(e: FormEvent) {
        e.preventDefault();
        setBusy('save');
        setResult(null);
        try {
            const res = await api<PrinterSettings & ValidationErrors>('PATCH', '/printer', draft);
            if (res.ok) {
                setDraft(res.data);
                setResult({ ok: true, text: 'Printer settings saved.' });
                onSaved(res.data);
            } else {
                setResult({ ok: false, text: firstError(res.data) });
            }
        } catch (err) {
            setResult({ ok: false, text: errorMessage(err) });
        }
        setBusy(null);
    }

    return (
        <form onSubmit={save} className="space-y-4">
            <div className="space-y-1">
                <Label htmlFor="printer-url">Printer address</Label>
                <Input
                    id="printer-url"
                    value={draft.url}
                    onChange={(e) => {
                        setDraft({ ...draft, url: e.target.value });
                        setResult(null);
                    }}
                    placeholder="e.g. 192.168.1.50 or printer.local"
                    autoComplete="off"
                    required
                />
                <p className="text-xs text-slate-500">
                    The IP address is usually on the printer&rsquo;s display or its network settings page.
                </p>
            </div>

            <ScanOptions value={draft} onChange={(options) => setDraft({ ...draft, ...options })} idPrefix="printer" />

            <p
                role="status"
                className={`min-h-5 text-xs font-medium ${result?.ok ? 'text-emerald-700' : 'text-red-600'}`}
            >
                {result?.text}
            </p>

            <div className="flex flex-wrap justify-end gap-2">
                {onCancel && (
                    <Button type="button" variant="ghost" onClick={onCancel}>
                        Back
                    </Button>
                )}
                <Button
                    type="button"
                    variant="outline"
                    onClick={testConnection}
                    disabled={busy !== null || !draft.url.trim()}
                >
                    {busy === 'test' ? 'Testing...' : 'Test connection'}
                </Button>
                <Button type="submit" variant="primary" disabled={busy !== null}>
                    {busy === 'save' ? 'Saving...' : 'Save'}
                </Button>
            </div>
        </form>
    );
}
