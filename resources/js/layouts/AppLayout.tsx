import { Link, router, usePage } from '@inertiajs/react';
import {
    ChevronLeft,
    FolderTree,
    Home,
    LogOut,
    Menu,
    Printer,
    Search,
    Sparkles,
    Tag as TagIcon,
    type LucideIcon,
} from 'lucide-react';
import { useEffect, useRef, useState, type FormEvent, type ReactNode } from 'react';
import { ProfileAvatar } from '@/components/ProfileAvatar';
import { Dialog } from '@/components/ui/dialog';
import type { SharedPageProps } from '@/types';

const ROOT_PAGES = ['/', '/search', '/chat'];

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
    const toast = typeof page.flash?.toast === 'string' ? page.flash.toast : null;
    const [searchQuery, setSearchQuery] = useState('');
    const [menuOpen, setMenuOpen] = useState(false);
    const searchRef = useRef<HTMLInputElement>(null);
    const path = page.url.split('?')[0];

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

    useEffect(() => setMenuOpen(false), [page.url]);

    function handleSearch(e: FormEvent) {
        e.preventDefault();
        router.get('/search', searchQuery.trim() ? { q: searchQuery.trim() } : {});
    }

    function isActive(prefix: string) {
        if (prefix === '/') return path === '/';
        return path === prefix || path.startsWith(`${prefix}/`);
    }

    // A home screen app has no browser back button, so inner pages bring their own.
    function goBack() {
        if (window.history.length > 1) window.history.back();
        else router.visit('/');
    }

    const householdActive = isActive('/') || isActive('/profiles') || isActive('/documents');
    const tabs: { href?: string; label: string; icon: LucideIcon; active: boolean }[] = [
        { href: '/', label: 'Household', icon: Home, active: householdActive },
        { href: '/search', label: 'Search', icon: Search, active: isActive('/search') },
        { href: '/chat', label: 'AI Chat', icon: Sparkles, active: isActive('/chat') },
        {
            label: 'More',
            icon: Menu,
            active: menuOpen || !(householdActive || isActive('/search') || isActive('/chat')),
        },
    ];

    return (
        <div className={`flex text-slate-900 ${fill ? 'h-dvh overflow-hidden bg-white' : 'min-h-dvh bg-slate-50'}`}>
            <aside className="hidden w-60 shrink-0 flex-col border-r border-slate-200 bg-white lg:flex">
                <div className="flex h-14 items-center gap-2.5 border-b border-slate-100 px-4">
                    <AppMark />
                    <Link href="/" className="text-sm font-semibold tracking-tight text-slate-900">
                        FamilyManager
                    </Link>
                </div>
                <div className="flex-1 overflow-y-auto px-3 py-4">
                    <Navigation isActive={isActive} />
                </div>
                <div className="border-t border-slate-100 px-3 py-3">
                    <Account />
                </div>
            </aside>

            <div className="flex min-w-0 flex-1 flex-col">
                <header className="sticky top-0 z-20 border-b border-slate-200 bg-white/95 pt-[env(safe-area-inset-top)] backdrop-blur">
                    <div className="flex h-14 items-center justify-between gap-4 pr-[max(1rem,env(safe-area-inset-right))] pl-[max(1rem,env(safe-area-inset-left))] lg:px-6">
                        <div className="flex min-w-0 flex-1 items-center gap-2">
                            {ROOT_PAGES.includes(path) ? (
                                <Link href="/" aria-label="Household" className="shrink-0 lg:hidden">
                                    <AppMark />
                                </Link>
                            ) : (
                                <button
                                    type="button"
                                    onClick={goBack}
                                    aria-label="Back"
                                    className="-ml-2 flex h-10 w-10 shrink-0 items-center justify-center rounded-full text-blue-600 active:bg-slate-100 lg:hidden"
                                >
                                    <ChevronLeft className="h-6 w-6" />
                                </button>
                            )}
                            <h1
                                className="min-w-0 truncate text-base font-semibold text-slate-900 lg:text-sm"
                                title={title}
                            >
                                {title || 'FamilyManager'}
                            </h1>
                        </div>

                        <form onSubmit={handleSearch} className="relative hidden w-full max-w-md shrink-0 lg:block">
                            <Search className="pointer-events-none absolute top-1/2 left-3 h-4 w-4 -translate-y-1/2 text-slate-400" />
                            <input
                                ref={searchRef}
                                type="search"
                                value={searchQuery}
                                onChange={(e) => setSearchQuery(e.target.value)}
                                placeholder="Search passports, invoices, OCR text, tags... (⌘K)"
                                className="h-9 w-full rounded-lg border border-slate-200 bg-slate-50 pr-3 pl-9 text-sm text-slate-900 placeholder:text-slate-400 focus:border-blue-500 focus:bg-white focus:ring-2 focus:ring-blue-500/20 focus:outline-none"
                            />
                        </form>
                    </div>
                </header>

                {toast && (
                    <div className="border-b border-emerald-200 bg-emerald-50 px-4 py-2 text-xs font-medium text-emerald-800 lg:px-6">
                        {toast}
                    </div>
                )}

                <main
                    className={
                        fill
                            ? 'flex min-h-0 w-full flex-1 flex-col pb-[calc(4rem+env(safe-area-inset-bottom))] lg:pb-0'
                            : `mx-auto w-full flex-1 pt-5 pr-[max(1rem,env(safe-area-inset-right))] pb-[calc(6rem+env(safe-area-inset-bottom))] pl-[max(1rem,env(safe-area-inset-left))] sm:px-6 lg:py-6 ${wide ? 'max-w-[1600px]' : 'max-w-6xl'}`
                    }
                >
                    {children}
                </main>
            </div>

            <nav
                aria-label="Main"
                className="fixed inset-x-0 bottom-0 z-30 border-t border-slate-200 bg-white/95 pb-[env(safe-area-inset-bottom)] backdrop-blur lg:hidden"
            >
                <div className="mx-auto grid h-16 max-w-md grid-cols-4">
                    {tabs.map(({ href, label, icon: Icon, active }) => {
                        const className = `flex flex-col items-center justify-center gap-1 text-[11px] font-medium transition-colors ${
                            active ? 'text-blue-600' : 'text-slate-500 active:text-slate-900'
                        }`;
                        const content = (
                            <>
                                <Icon className="h-6 w-6" strokeWidth={active ? 2.25 : 1.75} />
                                {label}
                            </>
                        );
                        return href ? (
                            <Link
                                key={label}
                                href={href}
                                className={className}
                                aria-current={active ? 'page' : undefined}
                            >
                                {content}
                            </Link>
                        ) : (
                            <button key={label} type="button" onClick={() => setMenuOpen(true)} className={className}>
                                {content}
                            </button>
                        );
                    })}
                </div>
            </nav>

            <Dialog open={menuOpen} onClose={() => setMenuOpen(false)} title="FamilyManager">
                <div className="-mx-2 space-y-5">
                    <Navigation isActive={isActive} />
                    <div className="border-t border-slate-100 px-2 pt-4">
                        <Account />
                    </div>
                </div>
            </Dialog>
        </div>
    );
}

function AppMark() {
    return <img src="/icon.svg" alt="" className="h-7 w-7 rounded-lg" />;
}

function Navigation({ isActive }: { isActive: (prefix: string) => boolean }) {
    const { sidebarProfiles = [], sidebarTags = [] } = usePage<SharedPageProps>().props;
    const people = sidebarProfiles.filter((p) => p.type === 'person');
    const assets = sidebarProfiles.filter((p) => p.type !== 'person');

    return (
        <nav className="space-y-5">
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
                <SidebarLink href="/printer" active={isActive('/printer')} icon={<Printer className="h-4 w-4" />}>
                    Printer
                </SidebarLink>
            </div>

            {people.length > 0 && (
                <NavSection title="Family Members">
                    {people.map((p) => (
                        <SidebarLink
                            key={p.id}
                            href={`/profiles/${p.id}`}
                            active={isActive(`/profiles/${p.id}`)}
                            icon={<ProfileAvatar profile={p} size="sm" />}
                        >
                            {p.name}
                        </SidebarLink>
                    ))}
                </NavSection>
            )}

            {assets.length > 0 && (
                <NavSection title="Household Assets">
                    {assets.map((p) => (
                        <SidebarLink
                            key={p.id}
                            href={`/profiles/${p.id}`}
                            active={isActive(`/profiles/${p.id}`)}
                            icon={<ProfileAvatar profile={p} size="sm" />}
                        >
                            {p.name}
                        </SidebarLink>
                    ))}
                </NavSection>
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
                                className={`inline-flex items-center gap-1 rounded-full px-2.5 py-1 text-xs font-medium transition-colors lg:px-2 lg:py-0.5 ${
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
    );
}

function NavSection({ title, children }: { title: string; children: ReactNode }) {
    return (
        <div>
            <p className="mb-1.5 px-2.5 text-[11px] font-semibold tracking-wider text-slate-400 uppercase">{title}</p>
            <div className="space-y-0.5">{children}</div>
        </div>
    );
}

function Account() {
    const { auth } = usePage<SharedPageProps>().props;
    if (!auth.user) return null;

    return (
        <div className="flex items-center justify-between gap-2">
            <div className="min-w-0">
                <p className="truncate text-sm font-medium text-slate-900 lg:text-xs">{auth.user.name}</p>
                <p className="truncate text-xs text-slate-500 lg:text-[11px]">{auth.user.email}</p>
            </div>
            <button
                type="button"
                onClick={() => router.post('/logout')}
                title="Sign out"
                aria-label="Sign out"
                className="flex h-10 w-10 shrink-0 items-center justify-center rounded-md text-slate-400 hover:bg-slate-100 hover:text-slate-700 lg:h-7 lg:w-7"
            >
                <LogOut className="h-4 w-4" />
            </button>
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
            className={`flex items-center gap-2.5 rounded-md px-2.5 py-2.5 text-[15px] transition-colors lg:py-1.5 lg:text-sm ${
                active ? 'bg-blue-50 font-medium text-blue-700' : 'text-slate-700 hover:bg-slate-100'
            }`}
        >
            {icon}
            <span className="truncate">{children}</span>
        </Link>
    );
}
