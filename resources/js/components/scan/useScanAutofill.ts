import { useState } from 'react';
import { api } from '@/lib/api';
import type { Scan } from '@/types';

function isSame(a: unknown, b: unknown) {
    return JSON.stringify(a) === JSON.stringify(b);
}

/** Attaches a scan to a form and remembers which values came from it. */
export function useScanAutofill<T extends object>(initial: T) {
    const [scan, setScan] = useState<Scan | null>(null);
    const [filled, setFilled] = useState<ReadonlySet<keyof T>>(new Set());

    /** Returns data with the suggestions added, leaving anything already entered alone. */
    function attach(next: Scan, data: T, suggestions: Partial<T>): T {
        const result = { ...data };
        const names = new Set<keyof T>();
        for (const key of Object.keys(suggestions) as (keyof T)[]) {
            const value = suggestions[key];
            if (value === undefined || !isSame(data[key], initial[key])) continue;
            result[key] = value as T[keyof T];
            names.add(key);
        }
        setScan(next);
        setFilled(names);
        return result;
    }

    function touch(key: keyof T) {
        if (!filled.has(key)) return;
        const next = new Set(filled);
        next.delete(key);
        setFilled(next);
    }

    function detach() {
        setScan(null);
        setFilled(new Set());
    }

    /** Asks first, then deletes the unsaved scan. Returns false when the user keeps it. */
    function discard(): boolean {
        if (!scan) return true;
        if (!confirm('Discard this scan? It has not been saved.')) return false;
        void api('DELETE', `/scans/${scan.id}`).catch(() => null);
        detach();
        return true;
    }

    return {
        scan,
        hasFilled: filled.size > 0,
        isFilled: (key: keyof T) => filled.has(key),
        mark: (key: keyof T) => (filled.has(key) ? 'border-violet-300 bg-violet-50' : ''),
        attach,
        touch,
        detach,
        discard,
    };
}
