export function csrfHeaders(): Record<string, string> {
    const token = document.cookie
        .split('; ')
        .find((row) => row.startsWith('XSRF-TOKEN='))
        ?.slice('XSRF-TOKEN='.length);
    return token ? { 'X-XSRF-TOKEN': decodeURIComponent(token) } : {};
}

export interface ApiResponse<T> {
    status: number;
    ok: boolean;
    data: T;
}

/** JSON request for the parts of a page that can't be a full page visit. */
export async function api<T>(method: string, url: string, body?: unknown): Promise<ApiResponse<T>> {
    const res = await fetch(url, {
        method,
        headers: {
            Accept: 'application/json',
            ...(body === undefined ? {} : { 'Content-Type': 'application/json' }),
            ...csrfHeaders(),
        },
        body: body === undefined ? undefined : JSON.stringify(body),
    });
    if (res.status === 401 || res.status === 403 || res.status === 419) {
        throw new Error('Your session has expired. Reload the page and sign in again.');
    }
    if (res.status >= 500) {
        throw new Error('FamilyManager ran into a problem. Please try again.');
    }
    const data = (res.status === 204 ? null : await res.json()) as T;
    return { status: res.status, ok: res.ok, data };
}

export function errorMessage(err: unknown): string {
    if (err instanceof TypeError) return "Can't reach FamilyManager. Check your connection and try again.";
    return err instanceof Error ? err.message : 'Something went wrong. Please try again.';
}
