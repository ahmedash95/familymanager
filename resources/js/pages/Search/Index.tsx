import { Head, Link, router } from '@inertiajs/react';
import { Folder, Search as SearchIcon } from 'lucide-react';
import { useState, type FormEvent } from 'react';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { Input, Label, Select } from '@/components/ui/input';
import { AppLayout } from '@/layouts/AppLayout';
import type { Category, DocumentEntity, Profile, Tag } from '@/types';

interface SearchProps {
    filters: {
        q: string;
        profile_id: number | null;
        category_id: number | null;
        tag_id: number | null;
        invoice_status: string;
    };
    results: DocumentEntity[];
    profiles: Profile[];
    categories: Category[];
    tags: Tag[];
}

export default function SearchIndex({ filters, results, profiles, categories, tags }: SearchProps) {
    const [q, setQ] = useState(filters.q || '');
    const [profileId, setProfileId] = useState(filters.profile_id ? String(filters.profile_id) : '');
    const [categoryId, setCategoryId] = useState(filters.category_id ? String(filters.category_id) : '');
    const [tagId, setTagId] = useState(filters.tag_id ? String(filters.tag_id) : '');
    const [invoiceStatus, setInvoiceStatus] = useState(filters.invoice_status || '');

    function submit(e: FormEvent) {
        e.preventDefault();
        const params: Record<string, string> = {};
        if (q.trim()) params.q = q.trim();
        if (profileId) params.profile_id = profileId;
        if (categoryId) params.category_id = categoryId;
        if (tagId) params.tag_id = tagId;
        if (invoiceStatus) params.invoice_status = invoiceStatus;
        router.get('/search', params, { preserveState: true });
    }

    return (
        <AppLayout title="Search">
            <Head title="Search" />

            <div className="space-y-6">
                <div>
                    <h2 className="text-xl font-semibold tracking-tight text-slate-900">
                        Full-Text &amp; Filtered Search
                    </h2>
                    <p className="text-sm text-slate-500">
                        Queries OCR text, entity titles, notes, profiles, nested categories, tags, and invoice fields
                        via SQLite FTS5.
                    </p>
                </div>

                <Card>
                    <CardContent className="px-4 pt-4 pb-4 sm:px-5 sm:pt-5 sm:pb-5">
                        <form onSubmit={submit} className="space-y-4">
                            <div className="flex gap-2">
                                <div className="relative flex-1">
                                    <SearchIcon className="pointer-events-none absolute top-1/2 left-3 h-4 w-4 -translate-y-1/2 text-slate-400" />
                                    <Input
                                        value={q}
                                        onChange={(e) => setQ(e.target.value)}
                                        type="search"
                                        enterKeyHint="search"
                                        placeholder="Search e.g. passport, Zahnarzt, Allianz, P2026..."
                                        className="pl-9"
                                    />
                                </div>
                                <Button type="submit" variant="primary">
                                    Search
                                </Button>
                            </div>

                            <div className="grid grid-cols-2 gap-3 lg:grid-cols-4">
                                <div className="space-y-1">
                                    <Label htmlFor="f-profile">Profile</Label>
                                    <Select
                                        id="f-profile"
                                        value={profileId}
                                        onChange={(e) => setProfileId(e.target.value)}
                                    >
                                        <option value="">All profiles</option>
                                        {profiles.map((p) => (
                                            <option key={p.id} value={p.id}>
                                                {p.name}
                                            </option>
                                        ))}
                                    </Select>
                                </div>
                                <div className="space-y-1">
                                    <Label htmlFor="f-category">
                                        Category<span className="hidden sm:inline"> (incl. subcategories)</span>
                                    </Label>
                                    <Select
                                        id="f-category"
                                        value={categoryId}
                                        onChange={(e) => setCategoryId(e.target.value)}
                                    >
                                        <option value="">All categories</option>
                                        {categories.map((c) => (
                                            <option key={c.id} value={c.id}>
                                                {c.parent_id ? '↳ ' : ''}
                                                {c.name}
                                            </option>
                                        ))}
                                    </Select>
                                </div>
                                <div className="space-y-1">
                                    <Label htmlFor="f-tag">Tag</Label>
                                    <Select id="f-tag" value={tagId} onChange={(e) => setTagId(e.target.value)}>
                                        <option value="">All tags</option>
                                        {tags.map((t) => (
                                            <option key={t.id} value={t.id}>
                                                #{t.name}
                                            </option>
                                        ))}
                                    </Select>
                                </div>
                                <div className="space-y-1">
                                    <Label htmlFor="f-invoice">Invoice Status</Label>
                                    <Select
                                        id="f-invoice"
                                        value={invoiceStatus}
                                        onChange={(e) => setInvoiceStatus(e.target.value)}
                                    >
                                        <option value="">Any</option>
                                        <option value="unpaid">Unpaid</option>
                                        <option value="paid">Paid</option>
                                        <option value="reimbursed">Reimbursed</option>
                                    </Select>
                                </div>
                            </div>
                        </form>
                    </CardContent>
                </Card>

                <div className="space-y-3">
                    <p className="text-xs font-medium text-slate-500">{results.length} matching document(s)</p>
                    {results.map((entity) => (
                        <Card key={entity.id} className="relative hover:border-slate-300 active:bg-slate-50">
                            <CardContent className="flex flex-col gap-3 py-4 sm:flex-row sm:flex-wrap sm:items-center sm:justify-between sm:gap-4">
                                <div className="min-w-0 flex-1">
                                    <Link
                                        href={`/documents/${entity.id}`}
                                        className="block break-words text-base font-semibold text-slate-900 after:absolute after:inset-0 after:rounded-xl hover:text-blue-600"
                                    >
                                        {entity.title}
                                    </Link>
                                    <div className="mt-1 flex flex-wrap items-center gap-2 text-xs text-slate-500">
                                        {entity.primary_profile && (
                                            <Link
                                                href={`/profiles/${entity.primary_profile.id}`}
                                                className="relative font-medium text-blue-600 hover:underline"
                                            >
                                                {entity.primary_profile.name}
                                            </Link>
                                        )}
                                        {entity.category && (
                                            <span className="inline-flex items-center gap-1">
                                                <Folder className="h-3.5 w-3.5 text-slate-400" />
                                                {entity.category.name}
                                            </span>
                                        )}
                                        <span>· {entity.versions?.length || 0} version(s)</span>
                                    </div>
                                </div>
                                <div className="flex flex-wrap items-center gap-1.5 empty:hidden">
                                    {entity.tags?.map((t) => (
                                        <Link key={t.id} href={`/tags/${t.id}`} className="relative">
                                            <Badge variant="secondary">#{t.name}</Badge>
                                        </Link>
                                    ))}
                                </div>
                            </CardContent>
                        </Card>
                    ))}
                </div>
            </div>
        </AppLayout>
    );
}
