import { Head, Link, router, useForm } from '@inertiajs/react';
import { ArrowUp, CheckCircle2, FileText, RefreshCw, Settings2, Square, Trash2, XCircle } from 'lucide-react';
import { useEffect, useRef, useState, type FormEvent, type KeyboardEvent } from 'react';
import { Markdown } from '@/components/Markdown';
import { Button, type ButtonProps } from '@/components/ui/button';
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

interface LiveReply {
    question: string;
    phase: 'searching' | 'thinking' | 'answering' | 'finished';
    thinking: string;
    answer: string;
    sources: ChatSource[];
    savedId: number | null;
    error: string | null;
}

type ChatEvent =
    | { type: 'sources'; sources?: ChatSource[] }
    | { type: 'thinking' | 'token' | 'error'; text?: string }
    | { type: 'done'; message_id?: number };

function applyEvent(reply: LiveReply, event: ChatEvent): LiveReply {
    switch (event.type) {
        case 'sources':
            return { ...reply, phase: 'thinking', sources: event.sources ?? [] };
        case 'thinking':
            return { ...reply, thinking: reply.thinking + (event.text ?? '') };
        case 'token':
            return { ...reply, phase: 'answering', answer: reply.answer + (event.text ?? '') };
        case 'done':
            return { ...reply, phase: 'finished', savedId: event.message_id ?? null };
        case 'error':
            return { ...reply, phase: 'finished', error: event.text ?? 'The reply was interrupted.' };
    }
}

function csrfHeaders(): Record<string, string> {
    const token = document.cookie
        .split('; ')
        .find((row) => row.startsWith('XSRF-TOKEN='))
        ?.slice('XSRF-TOKEN='.length);
    return token ? { 'X-XSRF-TOKEN': decodeURIComponent(token) } : {};
}

function reloadMessages() {
    return new Promise<void>((resolve) => {
        router.reload({ only: ['messages', 'indexStats'], onFinish: () => resolve() });
    });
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

    const [question, setQuestion] = useState('');
    const [profileId, setProfileId] = useState('');
    const [live, setLive] = useState<LiveReply | null>(null);
    const abort = useRef<AbortController | null>(null);
    const scroller = useRef<HTMLDivElement>(null);
    const followReply = useRef(true);

    const streaming = live !== null && live.phase !== 'finished';
    const showLive = live !== null && !messages.some((m) => m.id === live.savedId);
    const empty = messages.length === 0 && !showLive;

    useEffect(() => {
        const el = scroller.current;
        if (el && followReply.current) el.scrollTop = el.scrollHeight;
    }, [messages, live]);

    useEffect(() => () => abort.current?.abort(), []);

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

    async function ask(text: string) {
        text = text.trim();
        if (!text || abort.current) return;

        const controller = new AbortController();
        abort.current = controller;
        followReply.current = true;
        setQuestion('');

        // A stopped or failed reply is still on screen; swap in its saved copy first.
        if (live) await reloadMessages();

        setLive({
            question: text,
            phase: 'searching',
            thinking: '',
            answer: '',
            sources: [],
            savedId: null,
            error: null,
        });

        try {
            const res = await fetch('/chat/messages', {
                method: 'POST',
                signal: controller.signal,
                headers: { 'Content-Type': 'application/json', Accept: 'application/json', ...csrfHeaders() },
                body: JSON.stringify({ question: text, profile_id: profileId ? Number(profileId) : null }),
            });
            if (res.status === 401 || res.status === 403) {
                throw new Error('Your session has expired. Reload the page and sign in again.');
            }
            if (!res.ok || !res.body) {
                const body = (await res.json().catch(() => null)) as { message?: string } | null;
                throw new Error(body?.message || `The request failed (${res.status}).`);
            }

            const reader = res.body.getReader();
            const decoder = new TextDecoder();
            let buffer = '';
            let finished = false;
            for (;;) {
                const { done, value } = await reader.read();
                if (done) break;
                buffer += decoder.decode(value, { stream: true });
                const lines = buffer.split('\n');
                buffer = lines.pop() ?? '';
                for (const line of lines) {
                    if (!line) continue;
                    const event = JSON.parse(line) as ChatEvent;
                    finished ||= event.type === 'done' || event.type === 'error';
                    setLive((reply) => reply && applyEvent(reply, event));
                }
            }
            if (!finished) throw new Error('The connection closed before the reply finished.');
            await reloadMessages();
        } catch (err) {
            const error = controller.signal.aborted ? null : err instanceof Error ? err.message : 'The request failed.';
            setLive((reply) => reply && { ...reply, phase: 'finished', error });
        } finally {
            abort.current = null;
        }
    }

    function submitQuestion(e: FormEvent) {
        e.preventDefault();
        void ask(question);
    }

    function handleKeyDown(e: KeyboardEvent<HTMLTextAreaElement>) {
        if (e.key === 'Enter' && !e.shiftKey && !e.nativeEvent.isComposing) {
            e.preventDefault();
            void ask(question);
        }
    }

    async function testOllama() {
        setTestState({ loading: true, models: [] });
        try {
            const res = await fetch('/chat/test', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                    Accept: 'application/json',
                    ...csrfHeaders(),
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
        <AppLayout title="AI Chat" fill>
            <Head title="AI Chat" />

            <div className="flex shrink-0 items-center justify-between gap-3 px-4 py-2 sm:px-6">
                <p className="min-w-0 truncate text-xs text-slate-500">
                    <span className="font-medium text-slate-700">{settings.chat_model}</span>
                    <span className="hidden sm:inline">
                        {' · '}
                        {indexStats.embeddedChunks.toLocaleString()} of {indexStats.totalChunks.toLocaleString()} chunks
                        embedded
                    </span>
                </p>
                <div className="flex shrink-0 items-center gap-1">
                    <ToolbarButton
                        label={reindexing ? 'Embedding...' : 'Reindex'}
                        onClick={triggerReindex}
                        disabled={reindexing}
                    >
                        <RefreshCw className={`h-3.5 w-3.5 ${reindexing ? 'animate-spin' : ''}`} />
                    </ToolbarButton>
                    <ToolbarButton label="Settings" onClick={() => setShowSettings(true)}>
                        <Settings2 className="h-3.5 w-3.5" />
                    </ToolbarButton>
                    {messages.length > 0 && (
                        <ToolbarButton
                            label="Clear"
                            disabled={streaming}
                            onClick={() => {
                                if (confirm('Clear chat history?')) {
                                    router.delete('/chat/messages', { onSuccess: () => setLive(null) });
                                }
                            }}
                        >
                            <Trash2 className="h-3.5 w-3.5" />
                        </ToolbarButton>
                    )}
                </div>
            </div>

            <div className={`flex min-h-0 flex-1 flex-col ${empty ? 'overflow-y-auto' : ''}`}>
                {empty ? (
                    <div className="mx-auto mt-auto w-full max-w-3xl px-4 pt-6 pb-6 text-center sm:px-6">
                        <h2 className="text-2xl font-semibold tracking-tight text-balance text-slate-900 sm:text-3xl">
                            Ask about your family documents
                        </h2>
                        <p className="mt-2 text-sm text-slate-500">
                            Answers come from your own archive and stay on your own Ollama server.
                        </p>
                    </div>
                ) : (
                    <div
                        ref={scroller}
                        onScroll={(e) => {
                            const el = e.currentTarget;
                            followReply.current = el.scrollHeight - el.scrollTop - el.clientHeight < 60;
                        }}
                        className="min-h-0 flex-1 overflow-y-auto [scrollbar-gutter:stable_both-edges]"
                    >
                        <div className="mx-auto w-full max-w-3xl space-y-8 px-4 pt-4 pb-10 sm:px-6">
                            {messages.map((msg) =>
                                msg.role === 'user' ? (
                                    <UserMessage key={msg.id} text={msg.content} />
                                ) : (
                                    <div key={msg.id}>
                                        <Markdown text={msg.content} />
                                        <Sources sources={msg.sources} />
                                        <p className="mt-3 text-xs text-slate-500">
                                            {msg.created_at}
                                            {msg.model ? ` · ${msg.model}` : ''}
                                        </p>
                                    </div>
                                ),
                            )}
                            {showLive && <LiveExchange reply={live} />}
                        </div>
                    </div>
                )}

                <form
                    onSubmit={submitQuestion}
                    className={`relative mx-auto w-full max-w-3xl shrink-0 px-4 pb-3 sm:px-6 ${
                        empty
                            ? ''
                            : 'before:pointer-events-none before:absolute before:inset-x-0 before:bottom-full before:h-8 before:bg-linear-to-t before:from-white'
                    }`}
                >
                    <div className="rounded-2xl border border-slate-300 bg-white p-2 shadow-sm transition-colors focus-within:border-blue-500 focus-within:ring-3 focus-within:ring-blue-500/15">
                        <Textarea
                            value={question}
                            onChange={(e) => setQuestion(e.target.value)}
                            onKeyDown={handleKeyDown}
                            placeholder="Ask about your documents..."
                            aria-label="Message"
                            rows={1}
                            maxLength={2000}
                            className="field-sizing-content max-h-48 min-h-11 resize-none border-0 bg-transparent px-2.5 py-2 text-base leading-6 focus:ring-0 sm:text-[15px]"
                            autoFocus
                        />
                        <div className="flex items-center justify-between gap-2 pt-1">
                            <Select
                                value={profileId}
                                onChange={(e) => setProfileId(e.target.value)}
                                className="field-sizing-content h-8 w-auto max-w-60 cursor-pointer rounded-full border-0 bg-slate-100 py-0 text-xs font-medium text-slate-700 hover:bg-slate-200"
                                aria-label="Scope to profile"
                            >
                                <option value="">Entire household</option>
                                {profiles.map((p) => (
                                    <option key={p.id} value={p.id}>
                                        Only {p.name}
                                    </option>
                                ))}
                            </Select>
                            {streaming ? (
                                <Button
                                    key="stop"
                                    type="button"
                                    size="icon"
                                    className="rounded-full"
                                    aria-label="Stop"
                                    title="Stop"
                                    onClick={() => abort.current?.abort()}
                                >
                                    <Square className="h-3 w-3 fill-current" />
                                </Button>
                            ) : (
                                <Button
                                    key="send"
                                    type="submit"
                                    variant="primary"
                                    size="icon"
                                    className="rounded-full disabled:bg-slate-200 disabled:text-slate-500 disabled:opacity-100"
                                    aria-label="Send"
                                    title="Send"
                                    disabled={!question.trim()}
                                >
                                    <ArrowUp className="h-4 w-4" />
                                </Button>
                            )}
                        </div>
                    </div>
                    <p className="mt-2 text-center text-xs text-slate-500">
                        Answers can be wrong. Check the source document for anything important.
                    </p>
                </form>

                {empty && (
                    <div className="mx-auto mb-auto grid w-full max-w-3xl gap-2 px-4 pt-3 pb-8 sm:grid-cols-2 sm:px-6">
                        {STARTER_PROMPTS.map((prompt) => (
                            <button
                                key={prompt}
                                type="button"
                                onClick={() => void ask(prompt)}
                                className="cursor-pointer rounded-xl border border-slate-200 px-4 py-3 text-left text-sm leading-5 text-slate-700 transition-colors hover:border-slate-300 hover:bg-slate-50 focus-visible:ring-2 focus-visible:ring-blue-600 focus-visible:outline-none"
                            >
                                {prompt}
                            </button>
                        ))}
                    </div>
                )}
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

function ToolbarButton({ label, children, ...props }: { label: string } & ButtonProps) {
    return (
        <Button type="button" variant="ghost" size="sm" aria-label={label} title={label} {...props}>
            {children}
            <span className="hidden sm:inline">{label}</span>
        </Button>
    );
}

function UserMessage({ text }: { text: string }) {
    return (
        <div className="flex justify-end">
            <p className="max-w-[85%] rounded-2xl bg-slate-100 px-4 py-2.5 text-[15px] leading-6 break-words whitespace-pre-wrap text-slate-900">
                {text}
            </p>
        </div>
    );
}

function LiveExchange({ reply }: { reply: LiveReply }) {
    const waiting = reply.phase === 'searching' || reply.phase === 'thinking';

    return (
        <>
            <UserMessage text={reply.question} />
            <div>
                {waiting && (
                    <p role="status" className="flex items-center gap-2.5 text-[15px] leading-7 text-slate-500">
                        <span className="flex gap-1" aria-hidden="true">
                            {[0, 150, 300].map((delay) => (
                                <span
                                    key={delay}
                                    className="h-1.5 w-1.5 animate-bounce rounded-full bg-blue-600 motion-reduce:animate-none"
                                    style={{ animationDelay: `${delay}ms` }}
                                />
                            ))}
                        </span>
                        {reply.phase === 'searching' ? 'Searching your documents…' : 'Thinking…'}
                    </p>
                )}
                {reply.thinking && (
                    <details open={waiting} className="my-3 text-sm text-slate-500">
                        <summary className="cursor-pointer font-medium hover:text-slate-700">Reasoning</summary>
                        <p className="mt-2 border-l-2 border-slate-200 pl-4 leading-6 whitespace-pre-wrap">
                            {reply.thinking}
                        </p>
                    </details>
                )}
                {reply.answer && <Markdown text={reply.answer} streaming={reply.phase === 'answering'} />}
                {reply.phase === 'finished' && !reply.error && reply.savedId === null && (
                    <p className="mt-2 text-sm text-slate-500">Stopped.</p>
                )}
                {reply.error && (
                    <p role="alert" className="mt-2 rounded-lg bg-red-50 px-3 py-2 text-sm text-red-700">
                        {reply.error}
                    </p>
                )}
                {reply.phase === 'finished' && reply.answer && <Sources sources={reply.sources} />}
            </div>
        </>
    );
}

function Sources({ sources }: { sources: ChatSource[] | null }) {
    if (!sources || sources.length === 0) return null;

    return (
        <div className="mt-4">
            <p className="mb-2 text-xs font-medium text-slate-500">Sources</p>
            <div className="flex flex-wrap gap-2">
                {sources.map((src) => (
                    <Link
                        key={src.entity_id}
                        href={`/documents/${src.entity_id}`}
                        title={src.profile_name ? `${src.title} (${src.profile_name})` : src.title}
                        className="inline-flex max-w-full items-center gap-1.5 rounded-lg border border-slate-200 px-2.5 py-1.5 text-xs font-medium text-slate-700 transition-colors hover:border-blue-300 hover:bg-blue-50 hover:text-blue-700 sm:max-w-72"
                    >
                        <FileText className="h-3.5 w-3.5 shrink-0 text-blue-600" />
                        <span className="truncate">{src.title}</span>
                        {src.profile_name && (
                            <span className="shrink-0 font-normal text-slate-500">{src.profile_name}</span>
                        )}
                    </Link>
                ))}
            </div>
        </div>
    );
}
