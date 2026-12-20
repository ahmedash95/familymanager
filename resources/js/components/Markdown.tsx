import { memo } from 'react';
import ReactMarkdown, { type Components } from 'react-markdown';
import remarkGfm from 'remark-gfm';

const plugins = [remarkGfm];

const components: Components = {
    h1: ({ children }) => <h3 className="mt-6 mb-2 text-lg font-semibold text-slate-900">{children}</h3>,
    h2: ({ children }) => <h3 className="mt-6 mb-2 text-base font-semibold text-slate-900">{children}</h3>,
    h3: ({ children }) => <h4 className="mt-5 mb-1.5 font-semibold text-slate-900">{children}</h4>,
    h4: ({ children }) => <h5 className="mt-4 mb-1 font-semibold text-slate-900">{children}</h5>,
    p: ({ children }) => <p className="my-3">{children}</p>,
    ul: ({ children }) => (
        <ul className="my-3 list-disc space-y-1 pl-5 marker:text-slate-400 [li>&]:my-1">{children}</ul>
    ),
    ol: ({ children, start }) => (
        <ol start={start} className="my-3 list-decimal space-y-1 pl-6 marker:text-slate-500 [li>&]:my-1">
            {children}
        </ol>
    ),
    strong: ({ children }) => <strong className="font-semibold text-slate-900">{children}</strong>,
    a: ({ children, href }) => (
        <a
            href={href}
            target="_blank"
            rel="noopener noreferrer"
            className="text-blue-700 underline decoration-blue-300 underline-offset-2 hover:decoration-blue-700"
        >
            {children}
        </a>
    ),
    blockquote: ({ children }) => (
        <blockquote className="my-3 border-l-2 border-slate-300 pl-4 text-slate-600">{children}</blockquote>
    ),
    hr: () => <hr className="my-5 border-slate-200" />,
    code: ({ children }) => (
        <code className="rounded bg-slate-100 px-1 py-0.5 font-mono text-[0.875em] text-slate-900">{children}</code>
    ),
    pre: ({ children }) => (
        <pre className="my-3 overflow-x-auto rounded-lg bg-slate-100 p-4 text-sm leading-6 [&_code]:bg-transparent [&_code]:p-0">
            {children}
        </pre>
    ),
    table: ({ children }) => (
        <div className="my-4 overflow-x-auto rounded-lg border border-slate-200">
            <table className="w-full text-left text-sm tabular-nums">{children}</table>
        </div>
    ),
    th: ({ children, style }) => (
        <th style={style} className="bg-slate-50 px-3 py-2 font-semibold whitespace-nowrap text-slate-900">
            {children}
        </th>
    ),
    td: ({ children, style }) => (
        <td style={style} className="border-t border-slate-200 px-3 py-2 align-top">
            {children}
        </td>
    ),
};

// While a reply streams, "**bold" has no closing marker yet. Close it so the raw
// asterisks don't flash on screen.
function closeOpenBold(text: string) {
    const line = text.slice(text.lastIndexOf('\n') + 1);
    if (line.split('**').length % 2 === 1) return text;
    return text.endsWith('**') ? text.slice(0, -2) : `${text.trimEnd()}**`;
}

// Images are dropped: replies quote scanned documents, and a remote image URL planted
// in one could leak details to another server as soon as the reply is displayed.
export const Markdown = memo(function Markdown({ text, streaming = false }: { text: string; streaming?: boolean }) {
    return (
        <div
            className={`text-[15px] leading-7 break-words text-slate-800 [&>:first-child]:mt-0 [&>:last-child]:mb-0 ${
                streaming ? 'streaming-reply' : ''
            }`}
        >
            <ReactMarkdown remarkPlugins={plugins} components={components} disallowedElements={['img']}>
                {streaming ? closeOpenBold(text) : text}
            </ReactMarkdown>
        </div>
    );
});
