import type { InputHTMLAttributes, LabelHTMLAttributes, SelectHTMLAttributes, TextareaHTMLAttributes } from 'react';
import { Sparkles } from 'lucide-react';
import { cn } from './utils';

const fieldBase =
    'w-full rounded-md border border-slate-200 bg-white px-3 py-1.5 text-sm text-slate-900 placeholder:text-slate-400 focus:border-blue-500 focus:outline-none focus:ring-2 focus:ring-blue-500/20 disabled:opacity-50';

interface LabelProps extends LabelHTMLAttributes<HTMLLabelElement> {
    /** Marks a value that was filled in from a scan and still needs a look. */
    autofilled?: boolean;
}

export function Label({ className, autofilled = false, children, ...props }: LabelProps) {
    return (
        <label className={cn('block text-xs font-medium text-slate-700', className)} {...props}>
            {children}
            {autofilled && (
                <Sparkles className="ml-1 inline h-3 w-3 text-violet-600" aria-label="(filled in from the scan)" />
            )}
        </label>
    );
}

export function Input({ className, ...props }: InputHTMLAttributes<HTMLInputElement>) {
    return <input className={cn(fieldBase, 'h-10 sm:h-9', className)} {...props} />;
}

export function Textarea({ className, ...props }: TextareaHTMLAttributes<HTMLTextAreaElement>) {
    return <textarea className={cn(fieldBase, 'min-h-20 py-2', className)} {...props} />;
}

export function Select({ className, ...props }: SelectHTMLAttributes<HTMLSelectElement>) {
    return <select className={cn(fieldBase, 'h-10 sm:h-9', className)} {...props} />;
}
