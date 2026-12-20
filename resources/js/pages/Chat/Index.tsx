import { Head, Link, router, useForm } from '@inertiajs/react';
import { CheckCircle2, FileText, RefreshCw, Send, Settings2, Sparkles, Trash2, XCircle } from 'lucide-react';
import { useState, type FormEvent } from 'react';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { Dialog } from '@/components/ui/dialog';
import { Input, Label, Select, Textarea } from '@/components/ui/input';
import { AppLayout } from '@/layouts/AppLayout';
import type { Profile } from '@/types';

interface AISettings {
    id: number;
    ollama_url: string;
    chat_model: string;
    embed_model: string;
    system_prompt: string | null;
}

interface ChatSource {
    entity_id: number;
    title: string;
    profile_name: string;
    score: number;
}

interface ChatMessage {
    id: number;
    role: 'user' | 'assistant';
    content: string;
    sources: ChatSource[] | null;
    model: string | null;
    created_at: string;
}

interface ChatProps {
    settings: AISettings;
    messages: ChatMessage[];
    profiles: Profile[];
    indexStats: {
        totalEntities: number;
        totalChunks: number;
        embeddedChunks: number;
    };
}

const STARTER_PROMPTS = [
    "When does Ahmed's passport expire and what is the document number?",
    'Summarize my unpaid invoices with amounts and due dates',
    'Which documents are tagged tax-2026 across the household?',
    'What are the details of the Berlin Apartment lease?',
];

export default function ChatIndex({ settings, messages, profiles, indexStats }: ChatProps) {
    const [showSettings, setShowSettings] = useState(false);
    const [reindexing, setReindexing] = useState(false);
    const [testState, setTestState] = useState<{
        loading: boolean;
        ok?: boolean;
        error?: string;
        models: string[];
    }>({ loading: false, models: [] });

    const askForm = useForm<{
        question: string;
        profile_id: string;
    }>({
        question: '',
        profile_id: '',
    });

    const settingsForm = useForm<{
        ollama_url: string;
        chat_model: string;
        embed_model: string;
        system_prompt: string;
    }>({
        ollama_url: settings.ollama_url,
        chat_model: settings.chat_model,
        embed_model: settings.embed_model,
        system_prompt: settings.system_prompt || '',
    });

    function submitQuestion(e: FormEvent) {
        e.preventDefault();
        if (!askForm.data.question.trim()) return;
        askForm.post('/chat/messages', {
            preserveScroll: true,
            onSuccess: () => askForm.setData('question', ''),
        });
    }

    function sendStarter(prompt: string) {
        askForm.setData('question', prompt);
    }

    async function testOllama() {
        setTestState({ loading: true, models: [] });
        try {
            const csrf = document.cookie
                .split('; ')
                .find((row) => row.startsWith('XSRF-TOKEN='))
                ?.split('=')[1];
            const res = await fetch('/chat/test', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                    Accept: 'application/json',
                    ...(csrf ? { 'X-XSRF-TOKEN': decodeURIComponent(csrf) } : {}),
                },
                body: JSON.stringify({ ollama_url: settingsForm.data.ollama_url }),
            });
            const data = (await res.json()) as { ok: boolean; error?: string; models?: string[] };
            setTestState({
                loading: false,
                ok: data.ok,
                error: data.error,
                models: data.models || [],
            });
        } catch (err) {
            setTestState({
                loading: false,
                ok: false,
                error: err instanceof Error ? err.message : 'Network error',
                models: [],
            });
        }
    }

    function saveSettings(e: FormEvent) {
        e.preventDefault();
        settingsForm.patch('/chat/settings', {
            onSuccess: () => setShowSettings(false),
        });
    }

    function triggerReindex() {
        setReindexing(true);
        router.post(
            '/chat/reindex',
            {},
            {
                preserveScroll: true,
                onFinish: () => setReindexing(false),
            },
        );
    }

    return (
        <AppLayout title="AI Chat">
            <Head title="AI Chat" />

            <div className="flex h-[calc(100vh-8.5rem)] flex-col gap-4">
                <div className="flex flex-wrap items-center justify-between gap-3">
                    <div>
                        <div className="flex items-center gap-2">
                            <h2 className="text-xl font-semibold tracking-tight text-slate-900">Household AI Chat</h2>
                            <Badge variant="info">Ollama RAG</Badge>
                        </div>
                        <p className="mt-0.5 text-xs text-slate-500">
                            Endpoint: <code className="font-mono text-slate-700">{settings.ollama_url}</code> · Chat:{' '}
                            <code className="font-mono text-slate-700">{settings.chat_model}</code> · Embeddings:{' '}
                            <code className="font-mono text-slate-700">{settings.embed_model}</code> (
                            {indexStats.embeddedChunks}/{indexStats.totalChunks} chunks embedded)
                        </p>
                    </div>

                    <div className="flex flex-wrap items-center gap-2">
                        <Button variant="outline" size="sm" onClick={triggerReindex} disabled={reindexing}>
                            <RefreshCw className={`h-3.5 w-3.5 ${reindexing ? 'animate-spin' : ''}`} />
                            {reindexing ? 'Embedding...' : 'Reindex Embeddings'}
                        </Button>
                        <Button variant="outline" size="sm" onClick={() => setShowSettings(true)}>
                            <Settings2 className="h-3.5 w-3.5" />
                            Ollama Settings
                        </Button>
                        {messages.length > 0 && (
                            <Button
                                variant="ghost"
                                size="sm"
                                onClick={() => {
                                    if (confirm('Clear chat history?')) {
                                        router.delete('/chat/messages');
                                    }
                                }}
                            >
                                <Trash2 className="h-3.5 w-3.5" />
                                Clear
                            </Button>
                        )}
                    </div>
                </div>

                <Card className="flex min-h-0 flex-1 flex-col overflow-hidden">
                    <CardContent className="flex-1 space-y-4 overflow-y-auto p-5">
                        {messages.length === 0 ? (
                            <div className="flex h-full flex-col items-center justify-center py-8 text-center">
                                <span className="flex h-11 w-11 items-center justify-center rounded-xl bg-blue-50 text-blue-600">
                                    <Sparkles className="h-5 w-5" />
                                </span>
                                <h3 className="mt-3 text-base font-semibold text-slate-900">
                                    Ask your local Ollama about your family documents
                                </h3>
                                <p className="mt-1 max-w-md text-xs text-slate-500">
                                    Retrieves relevant document versions, OCR text, expiry dates, and invoice metadata
                                    using vector embeddings + SQLite FTS5, and sends them only to your own Ollama
                                    server.
                                </p>
                                <div className="mt-5 grid max-w-xl gap-2 sm:grid-cols-2">
                                    {STARTER_PROMPTS.map((prompt) => (
                                        <button
                                            key={prompt}
                                            type="button"
                                            onClick={() => sendStarter(prompt)}
                                            className="rounded-lg border border-slate-200 bg-slate-50 px-3 py-2.5 text-left text-xs text-slate-700 transition-colors hover:border-blue-300 hover:bg-blue-50/40"
                                        >
                                            {prompt}
                                        </button>
                                    ))}
                                </div>
                            </div>
                        ) : (
                            messages.map((msg) => (
                                <div
                                    key={msg.id}
                                    className={`flex ${msg.role === 'user' ? 'justify-end' : 'justify-start'}`}
                                >
                                    <div
                                        className={`max-w-2xl rounded-xl px-4 py-3 text-sm ${
                                            msg.role === 'user'
                                                ? 'bg-slate-900 text-white'
                                                : 'border border-slate-200 bg-slate-50 text-slate-900'
                                        }`}
                                    >
                                        <p className="whitespace-pre-wrap leading-relaxed">{msg.content}</p>

                                        {msg.role === 'assistant' && msg.sources && msg.sources.length > 0 && (
                                            <div className="mt-3 border-t border-slate-200/80 pt-2.5">
                                                <p className="mb-1.5 text-[11px] font-medium text-slate-500">
                                                    Referenced documents
                                                </p>
                                                <div className="flex flex-wrap gap-1.5">
                                                    {msg.sources.map((src) => (
                                                        <Link
                                                            key={src.entity_id}
                                                            href={`/documents/${src.entity_id}`}
                                                            className="inline-flex items-center gap-1.5 rounded-md border border-slate-200 bg-white px-2 py-1 text-xs font-medium text-slate-700 hover:border-blue-300 hover:text-blue-700"
                                                        >
                                                            <FileText className="h-3 w-3 text-blue-600" />
                                                            <span>{src.title}</span>
                                                            {src.profile_name && (
                                                                <span className="text-[11px] text-slate-400">
                                                                    ({src.profile_name})
                                                                </span>
                                                            )}
                                                        </Link>
                                                    ))}
                                                </div>
                                            </div>
                                        )}

                                        <p
                                            className={`mt-1.5 text-[10px] ${
                                                msg.role === 'user' ? 'text-slate-400' : 'text-slate-400'
                                            }`}
                                        >
                                            {msg.created_at}
                                            {msg.model ? ` · ${msg.model}` : ''}
                                        </p>
                                    </div>
                                </div>
                            ))
                        )}
                    </CardContent>

                    <form onSubmit={submitQuestion} className="border-t border-slate-200 bg-white p-3.5">
                        {askForm.errors.question && (
                            <p className="mb-2 rounded-md border border-red-200 bg-red-50 px-3 py-1.5 text-xs text-red-700">
                                {askForm.errors.question}
                            </p>
                        )}
                        <div className="flex flex-wrap items-center gap-2">
                            <Select
                                value={askForm.data.profile_id}
                                onChange={(e) => askForm.setData('profile_id', e.target.value)}
                                className="w-44 shrink-0"
                                aria-label="Scope to profile"
                            >
                                <option value="">Entire household</option>
                                {profiles.map((p) => (
                                    <option key={p.id} value={p.id}>
                                        Only {p.name}
                                    </option>
                                ))}
                            </Select>
                            <Input
                                value={askForm.data.question}
                                onChange={(e) => askForm.setData('question', e.target.value)}
                                placeholder="Ask about passports, renewals, invoices, leases..."
                                className="min-w-0 flex-1"
                                disabled={askForm.processing}
                            />
                            <Button type="submit" variant="primary" disabled={askForm.processing}>
                                <Send className="h-3.5 w-3.5" />
                                {askForm.processing ? 'Thinking...' : 'Ask'}
                            </Button>
                        </div>
                    </form>
                </Card>
            </div>

            <Dialog
                open={showSettings}
                onClose={() => setShowSettings(false)}
                title="Local Ollama Settings"
                description="Point FamilyManager at Ollama running on localhost, Docker host, or another machine on your LAN."
                className="max-w-lg"
            >
                <form onSubmit={saveSettings} className="space-y-4">
                    <div className="space-y-1">
                        <Label htmlFor="ollama-url">Ollama Network URL</Label>
                        <div className="flex gap-2">
                            <Input
                                id="ollama-url"
                                value={settingsForm.data.ollama_url}
                                onChange={(e) => settingsForm.setData('ollama_url', e.target.value)}
                                placeholder="http://192.168.1.50:11434"
                                required
                            />
                            <Button type="button" variant="outline" onClick={testOllama} disabled={testState.loading}>
                                {testState.loading ? 'Testing...' : 'Test'}
                            </Button>
                        </div>
                        {testState.ok === true && (
                            <p className="flex items-center gap-1.5 text-xs text-emerald-700">
                                <CheckCircle2 className="h-3.5 w-3.5" />
                                Connected! Found {testState.models.length} model(s).
                            </p>
                        )}
                        {testState.ok === false && (
                            <p className="flex items-center gap-1.5 text-xs text-red-600">
                                <XCircle className="h-3.5 w-3.5" />
                                {testState.error}
                            </p>
                        )}
                    </div>

                    <div className="grid grid-cols-2 gap-3">
                        <div className="space-y-1">
                            <Label htmlFor="chat-model">Chat Model</Label>
                            <Input
                                id="chat-model"
                                list="ollama-models-list"
                                value={settingsForm.data.chat_model}
                                onChange={(e) => settingsForm.setData('chat_model', e.target.value)}
                                placeholder="llama3.2"
                                required
                            />
                        </div>
                        <div className="space-y-1">
                            <Label htmlFor="embed-model">Embedding Model</Label>
                            <Input
                                id="embed-model"
                                list="ollama-models-list"
                                value={settingsForm.data.embed_model}
                                onChange={(e) => settingsForm.setData('embed_model', e.target.value)}
                                placeholder="nomic-embed-text"
                                required
                            />
                        </div>
                    </div>

                    {testState.models.length > 0 && (
                        <datalist id="ollama-models-list">
                            {testState.models.map((m) => (
                                <option key={m} value={m} />
                            ))}
                        </datalist>
                    )}

                    <div className="space-y-1">
                        <Label htmlFor="sys-prompt">System Prompt (optional override)</Label>
                        <Textarea
                            id="sys-prompt"
                            value={settingsForm.data.system_prompt}
                            onChange={(e) => settingsForm.setData('system_prompt', e.target.value)}
                            placeholder="Leave blank to use the built-in grounded household document prompt."
                        />
                    </div>

                    <div className="flex justify-end gap-2 pt-2">
                        <Button type="button" variant="outline" onClick={() => setShowSettings(false)}>
                            Cancel
                        </Button>
                        <Button type="submit" variant="primary" disabled={settingsForm.processing}>
                            {settingsForm.processing ? 'Saving...' : 'Save Settings'}
                        </Button>
                    </div>
                </form>
            </Dialog>
        </AppLayout>
    );
}
