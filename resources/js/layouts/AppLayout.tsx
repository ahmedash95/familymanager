import { Link, router, usePage } from '@inertiajs/react';
import { FolderTree, Home, LogOut, Search, Sparkles, Tag as TagIcon } from 'lucide-react';
import { useEffect, useRef, useState, type FormEvent, type ReactNode } from 'react';
import { ProfileAvatar } from '@/components/ProfileAvatar';
import type { SharedPageProps } from '@/types';

export function AppLayout({
    children,
    title,
    wide = false,
    fill = false,
}: {
    children: ReactNode;
    title?: string;
    wide?: boolean;
    /** Lock the page to the window height and let the content manage its own scrolling. */
    fill?: boolean;
}) {
    const page = usePage<SharedPageProps>();
    const { auth, sidebarProfiles = [], sidebarTags = [] } = page.props;
    const toast = typeof page.flash?.toast === 'string' ? page.flash.toast : null;
    const [searchQuery, setSearchQuery] = useState('');
    const searchRef = useRef<HTMLInputElement>(null);

    const people = sidebarProfiles.filter((p) => p.type === 'person');
    const assets = sidebarProfiles.filter((p) => p.type !== 'person');

    useEffect(() => {
        const onKeyDown = (e: KeyboardEvent) => {
            if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
                e.preventDefault();
                searchRef.current?.focus();
            }
        };
        window.addEventListener('keydown', onKeyDown);
        return () => window.removeEventListener('keydown', onKeyDown);
    }, []);

    function handleSearch(e: FormEvent) {
        e.preventDefault();
        router.get('/search', searchQuery.trim() ? { q: searchQuery.trim() } : {});
    }

    function isActive(prefix: string) {
        if (prefix === '/') return page.url === '/';
        return page.url === prefix || page.url.startsWith(`${prefix}?`) || page.url.startsWith(`${prefix}/`);
    }

    return (
        <div className={`flex text-slate-900 ${fill ? 'h-dvh overflow-hidden bg-white' : 'min-h-screen bg-slate-50'}`}>
            <aside className="hidden w-60 shrink-0 flex-col border-r border-slate-200 bg-white lg:flex">
                <div className="flex h-14 items-center gap-2.5 border-b border-slate-100 px-4">
                    <span className="flex h-7 w-7 items-center justify-center rounded-lg bg-blue-600 text-xs font-bold text-white">
                        FM
                    </span>
                    <Link href="/" className="text-sm font-semibold tracking-tight text-slate-900">
                        FamilyManager
                    </Link>
                </div>

                <nav className="flex-1 space-y-5 overflow-y-auto px-3 py-4">
                    <div className="space-y-0.5">
                        <SidebarLink href="/" active={isActive('/')} icon={<Home className="h-4 w-4" />}>
                            Household
                        </SidebarLink>
                        <SidebarLink href="/search" active={isActive('/search')} icon={<Search className="h-4 w-4" />}>
                            Search
                        </SidebarLink>
                        <SidebarLink href="/chat" active={isActive('/chat')} icon={<Sparkles className="h-4 w-4" />}>
                            AI Chat
                        </SidebarLink>
                        <SidebarLink
                            href="/categories"
                            active={isActive('/categories')}
                            icon={<FolderTree className="h-4 w-4" />}
                        >
                            Categories
                        </SidebarLink>
                        <SidebarLink href="/tags" active={isActive('/tags')} icon={<TagIcon className="h-4 w-4" />}>
                            Tags
                        </SidebarLink>
                    </div>

                    {people.length > 0 && (
                        <div>
                            <p className="mb-1.5 px-2.5 text-[11px] font-semibold tracking-wider text-slate-400 uppercase">
                                Family Members
                            </p>
                            <div className="space-y-0.5">
                                {people.map((p) => (
                                    <Link
                                        key={p.id}
                                        href={`/profiles/${p.id}`}
                                        className={`flex items-center gap-2.5 rounded-md px-2.5 py-1.5 text-sm transition-colors ${
                                            isActive(`/profiles/${p.id}`)
                                                ? 'bg-blue-50 font-medium text-blue-700'
                                                : 'text-slate-700 hover:bg-slate-100'
                                        }`}
                                    >
                                        <ProfileAvatar profile={p} size="sm" />
                                        <span className="truncate">{p.name}</span>
                                    </Link>
                                ))}
                            </div>
                        </div>
                    )}

                    {assets.length > 0 && (
                        <div>
                            <p className="mb-1.5 px-2.5 text-[11px] font-semibold tracking-wider text-slate-400 uppercase">
                                Household Assets
                            </p>
                            <div className="space-y-0.5">
                                {assets.map((p) => (
                                    <Link
                                        key={p.id}
                                        href={`/profiles/${p.id}`}
                                        className={`flex items-center gap-2.5 rounded-md px-2.5 py-1.5 text-sm transition-colors ${
                                            isActive(`/profiles/${p.id}`)
                                                ? 'bg-blue-50 font-medium text-blue-700'
                                                : 'text-slate-700 hover:bg-slate-100'
                                        }`}
                                    >
                                        <ProfileAvatar profile={p} size="sm" />
                                        <span className="truncate">{p.name}</span>
                                    </Link>
                                ))}
                            </div>
                        </div>
                    )}

                    {sidebarTags.length > 0 && (
                        <div>
                            <p className="mb-1.5 px-2.5 text-[11px] font-semibold tracking-wider text-slate-400 uppercase">
                                Tags
                            </p>
                            <div className="flex flex-wrap gap-1.5 px-2">
                                {sidebarTags.map((t) => (
                                    <Link
                                        key={t.id}
                                        href={`/tags/${t.id}`}
                                        className={`inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-xs font-medium transition-colors ${
                                            isActive(`/tags/${t.id}`)
                                                ? 'bg-blue-600 text-white'
                                                : 'bg-slate-100 text-slate-700 hover:bg-slate-200'
                                        }`}
                                    >
                                        <span
                                            className="h-1.5 w-1.5 rounded-full"
                                            style={{ backgroundColor: t.color || '#64748b' }}
                                        />
                                        {t.name}
                                    </Link>
                                ))}
                            </div>
                        </div>
                    )}
                </nav>

                {auth.user && (
                    <div className="flex items-center justify-between border-t border-slate-100 px-3 py-3">
                        <div className="min-w-0">
                            <p className="truncate text-xs font-medium text-slate-900">{auth.user.name}</p>
                            <p className="truncate text-[11px] text-slate-500">{auth.user.email}</p>
                        </div>
                        <button
                            type="button"
                            onClick={() => router.post('/logout')}
                            title="Sign out"
                            className="rounded-md p-1.5 text-slate-400 hover:bg-slate-100 hover:text-slate-700"
                        >
                            <LogOut className="h-4 w-4" />
                        </button>
                    </div>
                )}
            </aside>

            <div className="flex min-w-0 flex-1 flex-col">
                <header className="sticky top-0 z-20 flex h-14 items-center justify-between gap-4 border-b border-slate-200 bg-white/95 px-6 backdrop-blur">
                    <div className="flex shrink-0 items-center gap-3 lg:min-w-0 lg:flex-1 lg:shrink">
                        <Link href="/" className="shrink-0 text-sm font-semibold text-slate-900 lg:hidden">
                            FamilyManager
                        </Link>
                        {title && (
                            <h1
                                className="hidden min-w-0 truncate text-sm font-semibold text-slate-900 lg:block"
                                title={title}
                            >
                                {title}
                            </h1>
                        )}
                    </div>

                    <form onSubmit={handleSearch} className="relative w-full max-w-md min-w-0 lg:shrink-0">
                        <Search className="pointer-events-none absolute top-1/2 left-3 h-4 w-4 -translate-y-1/2 text-slate-400" />
                        <input
                            ref={searchRef}
                            type="search"
                            value={searchQuery}
                            onChange={(e) => setSearchQuery(e.target.value)}
                            placeholder="Search passports, invoices, OCR text, tags... (⌘K)"
                            className="h-9 w-full rounded-lg border border-slate-200 bg-slate-50 pr-3 pl-9 text-sm text-slate-900 placeholder:text-slate-400 focus:border-blue-500 focus:bg-white focus:outline-none focus:ring-2 focus:ring-blue-500/20"
                        />
                    </form>
                </header>

                {toast && (
                    <div className="border-b border-emerald-200 bg-emerald-50 px-6 py-2 text-xs font-medium text-emerald-800">
                        {toast}
                    </div>
                )}

                <main
                    className={
                        fill
                            ? 'flex min-h-0 w-full flex-1 flex-col'
                            : `mx-auto w-full flex-1 px-6 py-6 ${wide ? 'max-w-[1600px]' : 'max-w-6xl'}`
                    }
                >
                    {children}
                </main>
            </div>
        </div>
    );
}

function SidebarLink({
    href,
    active,
    icon,
    children,
}: {
    href: string;
    active: boolean;
    icon: ReactNode;
    children: ReactNode;
}) {
    return (
        <Link
            href={href}
            className={`flex items-center gap-2.5 rounded-md px-2.5 py-1.5 text-sm transition-colors ${
                active ? 'bg-blue-50 font-medium text-blue-700' : 'text-slate-700 hover:bg-slate-100'
            }`}
        >
            {icon}
            <span>{children}</span>
        </Link>
    );
}
