import { Head, Link, router, useForm } from '@inertiajs/react';
import {
    Calendar,
    FileText,
    Folder,
    Image as ImageIcon,
    Pin,
    Plus,
    Receipt,
    ScanLine,
    Trash2,
    Upload,
} from 'lucide-react';
import { useState, type FormEvent } from 'react';
import { ProfileAvatar } from '@/components/ProfileAvatar';
import { ScanAttachment } from '@/components/scan/ScanAttachment';
import { ScanDialog } from '@/components/scan/ScanDialog';
import { useScanAutofill } from '@/components/scan/useScanAutofill';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { Dialog } from '@/components/ui/dialog';
import { Input, Label, Select, Textarea } from '@/components/ui/input';
import { AppLayout } from '@/layouts/AppLayout';
import type { Category, DocumentEntity, Profile, Scan, Tag } from '@/types';

type NewDocument = {
    primary_profile_id: number;
    category_id: string;
    title: string;
    description: string;
    is_pinned: boolean;
    secondary_profile_ids: number[];
    tag_ids: number[];
    file: File | null;
    scan_id: number | null;
    version_label: string;
    version_status: string;
    issued_on: string;
    expires_on: string;
    invoice_vendor: string;
    invoice_number: string;
    invoice_date: string;
    invoice_due_date: string;
    invoice_amount: string;
    invoice_currency: string;
    invoice_status: string;
};

interface ProfileShowProps {
    profile: Profile;
    categories: Category[];
    entities: DocumentEntity[];
    totalCount: number;
    activeCategoryId: number | null;
    activeTagSlug: string;
    allProfiles: Profile[];
    allTags: Tag[];
}

export default function ProfileShow({
    profile,
    categories,
    entities,
    totalCount,
    activeCategoryId,
    activeTagSlug,
    allProfiles,
    allTags,
}: ProfileShowProps) {
    const [showNewDoc, setShowNewDoc] = useState(false);
    const [showInvoiceFields, setShowInvoiceFields] = useState(false);

    const initial: NewDocument = {
        primary_profile_id: profile.id,
        category_id: activeCategoryId ? String(activeCategoryId) : '',
        title: '',
        description: '',
        is_pinned: false,
        secondary_profile_ids: [],
        tag_ids: [],
        file: null,
        scan_id: null,
        version_label: '',
        version_status: 'current',
        issued_on: '',
        expires_on: '',
        invoice_vendor: '',
        invoice_number: '',
        invoice_date: '',
        invoice_due_date: '',
        invoice_amount: '',
        invoice_currency: 'EUR',
        invoice_status: '',
    };
    const form = useForm<NewDocument>(initial);
    const auto = useScanAutofill(initial);
    const [showScan, setShowScan] = useState(false);

    const childrenByParent = new Map<number | null, Category[]>();
    for (const c of categories) {
        const key = c.parent_id ?? null;
        const list = childrenByParent.get(key) || [];
        list.push(c);
        childrenByParent.set(key, list);
    }

    function applyFilter(catId: number | null, tagSlug: string) {
        const params: Record<string, string | number> = {};
        if (catId !== null) params.category = catId;
        if (tagSlug) params.tag = tagSlug;
        router.get(`/profiles/${profile.id}`, params, { preserveState: true });
    }

    function renderCategoryTree(parentId: number | null, depth: number) {
        const nodes = childrenByParent.get(parentId) || [];
        return nodes.map((cat) => {
            const active = activeCategoryId === cat.id;
            return (
                <div key={cat.id}>
                    <button
                        type="button"
                        onClick={() => applyFilter(active ? null : cat.id, activeTagSlug)}
                        className={`flex w-full items-center justify-between gap-2 rounded-md py-1.5 pr-2 text-left text-sm transition-colors ${
                            active ? 'bg-blue-50 font-medium text-blue-700' : 'text-slate-700 hover:bg-slate-100'
                        }`}
                        style={{ paddingLeft: `${depth * 14 + 8}px` }}
                    >
                        <span className="flex min-w-0 items-center gap-2">
                            <Folder className={`h-3.5 w-3.5 shrink-0 ${active ? 'text-blue-600' : 'text-slate-400'}`} />
                            <span className="truncate">{cat.name}</span>
                        </span>
                        {(cat.entity_count ?? 0) > 0 && (
                            <span className="text-xs text-slate-400">{cat.entity_count}</span>
                        )}
                    </button>
                    {renderCategoryTree(cat.id, depth + 1)}
                </div>
            );
        });
    }

    function flattenCategories(parentId: number | null, depth: number): { category: Category; depth: number }[] {
        return (childrenByParent.get(parentId) || []).flatMap((category) => [
            { category, depth },
            ...flattenCategories(category.id, depth + 1),
        ]);
    }

    function toggleId(list: number[], id: number): number[] {
        return list.includes(id) ? list.filter((x) => x !== id) : [...list, id];
    }

    function edit<K extends keyof NewDocument>(field: K, value: NewDocument[K]) {
        auto.touch(field);
        form.setData((data) => ({ ...data, [field]: value }));
    }

    function openNewDocument() {
        form.setData('primary_profile_id', profile.id);
        form.setData('category_id', activeCategoryId ? String(activeCategoryId) : '');
        setShowNewDoc(true);
    }

    function closeNewDocument() {
        if (!auto.scan) {
            setShowNewDoc(false);
        } else if (auto.discard()) {
            form.reset();
            setShowNewDoc(false);
        }
    }

    function fillFromScan(scan: Scan) {
        const s = scan.suggestions ?? {};
        const data = auto.attach(
            scan,
            { ...form.data, primary_profile_id: profile.id, category_id: initial.category_id },
            {
                title: s.title,
                description: s.description,
                category_id: categories.some((c) => c.id === s.category_id) ? String(s.category_id) : undefined,
                tag_ids: s.tag_ids,
                issued_on: s.issued_on,
                expires_on: s.expires_on,
                invoice_vendor: s.invoice_vendor,
                invoice_number: s.invoice_number,
                invoice_date: s.invoice_date,
                invoice_due_date: s.invoice_due_date,
                invoice_amount: s.invoice_amount,
                invoice_currency: s.invoice_currency,
            },
        );
        form.setData({ ...data, file: null, scan_id: scan.id });
        if (s.invoice_vendor || s.invoice_number || s.invoice_amount || s.invoice_date || s.invoice_due_date) {
            setShowInvoiceFields(true);
        }
        setShowScan(false);
        setShowNewDoc(true);
    }

    const suggestedProfile = allProfiles.find((p) => p.id === auto.scan?.suggestions?.profile_id);

    function submitDocument(e: FormEvent) {
        e.preventDefault();
        form.post('/documents', {
            forceFormData: true,
            onSuccess: () => {
                setShowNewDoc(false);
                auto.detach();
                form.reset();
            },
        });
    }

    const otherProfiles = allProfiles.filter((p) => p.id !== profile.id);

    return (
        <AppLayout title={profile.name}>
            <Head title={profile.name} />

            <div className="space-y-6">
                <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
                    <div className="flex min-w-0 items-center gap-3.5">
                        <ProfileAvatar profile={profile} size="lg" />
                        <div className="min-w-0">
                            <div className="flex flex-wrap items-center gap-2">
                                <h2 className="text-xl font-semibold tracking-tight text-slate-900">{profile.name}</h2>
                                <Badge variant="outline" className="capitalize">
                                    {profile.type}
                                </Badge>
                            </div>
                            {profile.notes && <p className="mt-0.5 text-sm text-slate-500">{profile.notes}</p>}
                        </div>
                    </div>

                    <div className="flex items-center gap-2">
                        <Button variant="primary" className="flex-1 sm:flex-none" onClick={openNewDocument}>
                            <Plus className="h-4 w-4" />
                            Add Document
                        </Button>
                        <Button variant="outline" className="flex-1 sm:flex-none" onClick={() => setShowScan(true)}>
                            <ScanLine className="h-4 w-4" />
                            <span className="sm:hidden">Scan</span>
                            <span className="hidden sm:inline">Scan document</span>
                        </Button>
                        <Button
                            variant="outline"
                            size="icon"
                            title="Delete profile"
                            onClick={() => {
                                if (confirm(`Delete profile "${profile.name}" and its primary documents?`)) {
                                    router.delete(`/profiles/${profile.id}`);
                                }
                            }}
                        >
                            <Trash2 className="h-4 w-4 text-slate-500 hover:text-red-600" />
                        </Button>
                    </div>
                </div>

                <div className="grid grid-cols-1 gap-6 lg:grid-cols-[240px_minmax(0,1fr)]">
                    <div className="grid grid-cols-2 gap-2 lg:hidden">
                        <div className="space-y-1">
                            <Label htmlFor="filter-category">Category</Label>
                            <Select
                                id="filter-category"
                                value={activeCategoryId ?? ''}
                                onChange={(e) =>
                                    applyFilter(e.target.value ? Number(e.target.value) : null, activeTagSlug)
                                }
                            >
                                <option value="">All documents ({totalCount})</option>
                                {flattenCategories(null, 0).map(({ category, depth }) => (
                                    <option key={category.id} value={category.id}>
                                        {'\u2002'.repeat(depth * 2)}
                                        {category.name}
                                        {(category.entity_count ?? 0) > 0 ? ` (${category.entity_count})` : ''}
                                    </option>
                                ))}
                            </Select>
                        </div>
                        <div className="space-y-1">
                            <Label htmlFor="filter-tag">Tag</Label>
                            <Select
                                id="filter-tag"
                                value={activeTagSlug}
                                onChange={(e) => applyFilter(activeCategoryId, e.target.value)}
                            >
                                <option value="">All tags</option>
                                {allTags.map((t) => (
                                    <option key={t.id} value={t.slug}>
                                        #{t.name}
                                    </option>
                                ))}
                            </Select>
                        </div>
                    </div>

                    <aside className="hidden space-y-4 lg:block">
                        <Card>
                            <CardContent className="p-3">
                                <div className="mb-2 flex items-center justify-between px-2">
                                    <span className="text-xs font-semibold tracking-wider text-slate-500 uppercase">
                                        Categories
                                    </span>
                                    <Link href="/categories" className="text-xs text-blue-600 hover:underline">
                                        Manage
                                    </Link>
                                </div>
                                <button
                                    type="button"
                                    onClick={() => applyFilter(null, activeTagSlug)}
                                    className={`mb-1 flex w-full items-center justify-between rounded-md px-2 py-1.5 text-left text-sm ${
                                        activeCategoryId === null
                                            ? 'bg-blue-50 font-medium text-blue-700'
                                            : 'text-slate-700 hover:bg-slate-100'
                                    }`}
                                >
                                    <span>All documents</span>
                                    <span className="text-xs text-slate-400">{totalCount}</span>
                                </button>
                                <div className="space-y-0.5">{renderCategoryTree(null, 0)}</div>
                            </CardContent>
                        </Card>

                        {allTags.length > 0 && (
                            <Card>
                                <CardContent className="p-3">
                                    <p className="mb-2 px-1 text-xs font-semibold tracking-wider text-slate-500 uppercase">
                                        Filter by Tag
                                    </p>
                                    <div className="flex flex-wrap gap-1.5">
                                        {allTags.map((t) => {
                                            const active = activeTagSlug === t.slug;
                                            return (
                                                <button
                                                    key={t.id}
                                                    type="button"
                                                    onClick={() => applyFilter(activeCategoryId, active ? '' : t.slug)}
                                                    className={`rounded-full px-2.5 py-0.5 text-xs font-medium transition-colors ${
                                                        active
                                                            ? 'bg-blue-600 text-white'
                                                            : 'bg-slate-100 text-slate-700 hover:bg-slate-200'
                                                    }`}
                                                >
                                                    {t.name}
                                                </button>
                                            );
                                        })}
                                    </div>
                                </CardContent>
                            </Card>
                        )}
                    </aside>

                    <div className="space-y-3">
                        {(activeCategoryId !== null || activeTagSlug) && (
                            <div className="flex items-center justify-between gap-3 rounded-lg border border-blue-100 bg-blue-50/60 px-3.5 py-2 text-xs text-blue-800">
                                <span>
                                    Showing {entities.length} matching document(s)
                                    {activeTagSlug ? ` tagged #${activeTagSlug}` : ''}
                                </span>
                                <button
                                    type="button"
                                    onClick={() => applyFilter(null, '')}
                                    className="-my-2 shrink-0 py-2 font-medium underline"
                                >
                                    Clear filters
                                </button>
                            </div>
                        )}

                        {entities.length === 0 ? (
                            <Card>
                                <CardContent className="flex flex-col items-center justify-center py-12 text-center">
                                    <FileText className="h-9 w-9 text-slate-300" />
                                    <p className="mt-3 text-sm font-medium text-slate-900">No documents found</p>
                                    <p className="mt-1 text-xs text-slate-500">
                                        Add a document entity like &ldquo;{profile.name}&rsquo;s Passport&rdquo; and
                                        attach its versions and photos.
                                    </p>
                                    <Button
                                        variant="primary"
                                        size="sm"
                                        className="mt-4"
                                        onClick={() => setShowNewDoc(true)}
                                    >
                                        <Plus className="h-3.5 w-3.5" />
                                        Add Document
                                    </Button>
                                </CardContent>
                            </Card>
                        ) : (
                            entities.map((entity) => {
                                const current =
                                    entity.versions?.find((v) => v.status === 'current' && !v.is_companion) ||
                                    entity.versions?.[0];
                                const companionCount = entity.versions?.filter((v) => v.is_companion).length || 0;
                                return (
                                    <Card
                                        key={entity.id}
                                        className="relative transition-colors hover:border-slate-300 active:bg-slate-50"
                                    >
                                        <CardContent className="flex flex-col gap-3 py-4 sm:flex-row sm:flex-wrap sm:items-start sm:justify-between sm:gap-4">
                                            <div className="min-w-0 flex-1 space-y-1.5">
                                                <div className="flex flex-wrap items-center gap-2">
                                                    <Link
                                                        href={`/documents/${entity.id}`}
                                                        className="min-w-0 break-words text-base font-semibold text-slate-900 after:absolute after:inset-0 after:rounded-xl hover:text-blue-600"
                                                    >
                                                        {entity.title}
                                                    </Link>
                                                    {entity.is_pinned && (
                                                        <Badge variant="info">
                                                            <Pin className="h-3 w-3" /> Pinned
                                                        </Badge>
                                                    )}
                                                    {entity.primary_profile_id !== profile.id &&
                                                        entity.primary_profile && (
                                                            <Badge variant="outline">
                                                                Shared from {entity.primary_profile.name}
                                                            </Badge>
                                                        )}
                                                </div>

                                                {entity.description && (
                                                    <p className="line-clamp-2 text-xs text-slate-500">
                                                        {entity.description}
                                                    </p>
                                                )}

                                                <div className="flex flex-wrap items-center gap-2 pt-0.5 text-xs text-slate-500">
                                                    {entity.category && (
                                                        <span className="inline-flex items-center gap-1 font-medium text-slate-700">
                                                            <Folder className="h-3.5 w-3.5 text-slate-400" />
                                                            {entity.category.name}
                                                        </span>
                                                    )}
                                                    <span>{entity.versions?.length || 0} version(s)</span>
                                                    {companionCount > 0 && (
                                                        <span className="inline-flex items-center gap-1 text-blue-700">
                                                            <ImageIcon className="h-3.5 w-3.5" />
                                                            {companionCount} companion file(s)
                                                        </span>
                                                    )}
                                                    {current?.expires_on && (
                                                        <span className="inline-flex items-center gap-1 text-amber-700">
                                                            <Calendar className="h-3.5 w-3.5" />
                                                            Expires {current.expires_on}
                                                        </span>
                                                    )}
                                                    {current?.invoice_amount && (
                                                        <span className="inline-flex items-center gap-1 text-slate-700">
                                                            <Receipt className="h-3.5 w-3.5" />
                                                            {current.invoice_amount} {current.invoice_currency || 'EUR'}
                                                            {current.invoice_status
                                                                ? ` (${current.invoice_status})`
                                                                : ''}
                                                        </span>
                                                    )}
                                                </div>
                                            </div>

                                            <div className="flex flex-wrap items-center gap-1.5 empty:hidden">
                                                {entity.tags?.map((t) => (
                                                    <Link key={t.id} href={`/tags/${t.id}`} className="relative">
                                                        <Badge variant="secondary" className="hover:bg-slate-200">
                                                            #{t.name}
                                                        </Badge>
                                                    </Link>
                                                ))}
                                            </div>
                                        </CardContent>
                                    </Card>
                                );
                            })
                        )}
                    </div>
                </div>
            </div>

            <Dialog
                open={showNewDoc}
                onClose={closeNewDocument}
                title={`Add Document to ${profile.name}`}
                description="Create a logical document entity (e.g. Passport, Insurance Policy) and upload its first file."
                className="max-w-xl"
            >
                <form onSubmit={submitDocument} className="space-y-4">
                    {suggestedProfile && suggestedProfile.id !== profile.id && (
                        <div className="flex flex-wrap items-center justify-between gap-2 rounded-lg border border-violet-200 bg-violet-50 px-3 py-2 text-xs text-slate-700">
                            {form.data.primary_profile_id === suggestedProfile.id ? (
                                <>
                                    <span>This document will be filed under {suggestedProfile.name}.</span>
                                    <button
                                        type="button"
                                        onClick={() => edit('primary_profile_id', profile.id)}
                                        className="font-medium text-blue-600 hover:underline"
                                    >
                                        Keep it under {profile.name}
                                    </button>
                                </>
                            ) : (
                                <>
                                    <span>This document mentions {suggestedProfile.name}.</span>
                                    <button
                                        type="button"
                                        onClick={() => edit('primary_profile_id', suggestedProfile.id)}
                                        className="font-medium text-blue-600 hover:underline"
                                    >
                                        File it under {suggestedProfile.name} instead
                                    </button>
                                </>
                            )}
                        </div>
                    )}
                    <div className="space-y-1">
                        <Label htmlFor="doc-title" autofilled={auto.isFilled('title')}>
                            Document Entity Name
                        </Label>
                        <Input
                            id="doc-title"
                            className={auto.mark('title')}
                            value={form.data.title}
                            onChange={(e) => edit('title', e.target.value)}
                            placeholder="e.g. Ahmed's Passport, Dental Invoice 2026"
                            required
                        />
                        {form.errors.title && <p className="text-xs text-red-600">{form.errors.title}</p>}
                    </div>

                    <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
                        <div className="space-y-1">
                            <Label htmlFor="doc-cat" autofilled={auto.isFilled('category_id')}>
                                Category
                            </Label>
                            <Select
                                id="doc-cat"
                                className={auto.mark('category_id')}
                                value={form.data.category_id}
                                onChange={(e) => edit('category_id', e.target.value)}
                            >
                                <option value="">Uncategorized</option>
                                {categories.map((c) => (
                                    <option key={c.id} value={c.id}>
                                        {c.parent_id ? '↳ ' : ''}
                                        {c.name}
                                    </option>
                                ))}
                            </Select>
                        </div>

                        <div className="flex items-end sm:pb-1">
                            <label className="flex items-center gap-2 py-1 text-sm font-medium text-slate-700 sm:py-0 sm:text-xs">
                                <input
                                    type="checkbox"
                                    checked={form.data.is_pinned}
                                    onChange={(e) => edit('is_pinned', e.target.checked)}
                                    className="rounded border-slate-300"
                                />
                                Pin to top of {profile.name}&rsquo;s profile
                            </label>
                        </div>
                    </div>

                    <div className="space-y-1">
                        <Label htmlFor="doc-desc" autofilled={auto.isFilled('description')}>
                            Description (optional)
                        </Label>
                        <Textarea
                            id="doc-desc"
                            className={auto.mark('description')}
                            value={form.data.description}
                            onChange={(e) => edit('description', e.target.value)}
                            placeholder="Notes about this record..."
                        />
                    </div>

                    <div className="rounded-lg border border-dashed border-slate-300 bg-slate-50 p-4">
                        {auto.scan ? (
                            <ScanAttachment scan={auto.scan} filled={auto.hasFilled} error={form.errors.scan_id} />
                        ) : (
                            <>
                                <Label htmlFor="doc-file" className="mb-1.5 flex items-center gap-1.5">
                                    <Upload className="h-3.5 w-3.5 text-slate-500" />
                                    Initial File (PDF, PNG, JPG, TXT)
                                </Label>
                                <input
                                    id="doc-file"
                                    type="file"
                                    onChange={(e) => edit('file', e.target.files?.[0] || null)}
                                    className="block w-full text-xs text-slate-600 file:mr-3 file:rounded-md file:border-0 file:bg-slate-900 file:px-3 file:py-2 file:text-xs file:font-medium file:text-white hover:file:bg-slate-800 sm:file:py-1.5"
                                />
                            </>
                        )}
                        <div className="mt-3 grid grid-cols-1 gap-3 sm:grid-cols-3 sm:gap-2">
                            <div>
                                <Label htmlFor="doc-vlabel" autofilled={auto.isFilled('version_label')}>
                                    Version Label
                                </Label>
                                <Input
                                    id="doc-vlabel"
                                    className={auto.mark('version_label')}
                                    value={form.data.version_label}
                                    onChange={(e) => edit('version_label', e.target.value)}
                                    placeholder="e.g. 2026 Renewal"
                                />
                            </div>
                            <div>
                                <Label htmlFor="doc-issued" autofilled={auto.isFilled('issued_on')}>
                                    Issued On
                                </Label>
                                <Input
                                    id="doc-issued"
                                    type="date"
                                    className={auto.mark('issued_on')}
                                    value={form.data.issued_on}
                                    onChange={(e) => edit('issued_on', e.target.value)}
                                />
                            </div>
                            <div>
                                <Label htmlFor="doc-expires" autofilled={auto.isFilled('expires_on')}>
                                    Expires On
                                </Label>
                                <Input
                                    id="doc-expires"
                                    type="date"
                                    className={auto.mark('expires_on')}
                                    value={form.data.expires_on}
                                    onChange={(e) => edit('expires_on', e.target.value)}
                                />
                            </div>
                        </div>
                    </div>

                    {allTags.length > 0 && (
                        <div className="space-y-1.5">
                            <Label autofilled={auto.isFilled('tag_ids')}>Tags (links across multiple pages)</Label>
                            <div className="flex flex-wrap gap-1.5">
                                {allTags.map((t) => {
                                    const selected = form.data.tag_ids.includes(t.id);
                                    return (
                                        <button
                                            key={t.id}
                                            type="button"
                                            onClick={() => edit('tag_ids', toggleId(form.data.tag_ids, t.id))}
                                            className={`rounded-full px-3 py-1.5 text-xs font-medium sm:px-2.5 sm:py-0.5 ${
                                                selected
                                                    ? 'bg-blue-600 text-white'
                                                    : 'bg-slate-100 text-slate-700 hover:bg-slate-200'
                                            }`}
                                        >
                                            #{t.name}
                                        </button>
                                    );
                                })}
                            </div>
                        </div>
                    )}

                    {otherProfiles.length > 0 && (
                        <div className="space-y-1.5">
                            <Label>Also link to other profiles (optional)</Label>
                            <div className="flex flex-wrap gap-1.5">
                                {otherProfiles.map((p) => {
                                    const selected = form.data.secondary_profile_ids.includes(p.id);
                                    return (
                                        <button
                                            key={p.id}
                                            type="button"
                                            onClick={() =>
                                                edit(
                                                    'secondary_profile_ids',
                                                    toggleId(form.data.secondary_profile_ids, p.id),
                                                )
                                            }
                                            className={`rounded-full px-3 py-1.5 text-xs font-medium sm:px-2.5 sm:py-0.5 ${
                                                selected
                                                    ? 'bg-slate-900 text-white'
                                                    : 'bg-slate-100 text-slate-700 hover:bg-slate-200'
                                            }`}
                                        >
                                            {p.name}
                                        </button>
                                    );
                                })}
                            </div>
                        </div>
                    )}

                    <div className="border-t border-slate-100 pt-3">
                        <button
                            type="button"
                            onClick={() => setShowInvoiceFields((v) => !v)}
                            className="py-1 text-sm font-medium text-blue-600 hover:underline sm:py-0 sm:text-xs"
                        >
                            {showInvoiceFields
                                ? '− Hide invoice fields'
                                : '+ Add invoice fields (vendor, amount, due date)'}
                        </button>
                        {showInvoiceFields && (
                            <div className="mt-3 grid grid-cols-2 gap-3">
                                <div className="space-y-1">
                                    <Label htmlFor="inv-vendor" autofilled={auto.isFilled('invoice_vendor')}>
                                        Vendor / Issuer
                                    </Label>
                                    <Input
                                        id="inv-vendor"
                                        className={auto.mark('invoice_vendor')}
                                        value={form.data.invoice_vendor}
                                        onChange={(e) => edit('invoice_vendor', e.target.value)}
                                    />
                                </div>
                                <div className="space-y-1">
                                    <Label htmlFor="inv-number" autofilled={auto.isFilled('invoice_number')}>
                                        Invoice #
                                    </Label>
                                    <Input
                                        id="inv-number"
                                        className={auto.mark('invoice_number')}
                                        value={form.data.invoice_number}
                                        onChange={(e) => edit('invoice_number', e.target.value)}
                                    />
                                </div>
                                <div className="space-y-1">
                                    <Label htmlFor="inv-amount" autofilled={auto.isFilled('invoice_amount')}>
                                        Amount
                                    </Label>
                                    <Input
                                        id="inv-amount"
                                        placeholder="185.00"
                                        className={auto.mark('invoice_amount')}
                                        value={form.data.invoice_amount}
                                        onChange={(e) => edit('invoice_amount', e.target.value)}
                                    />
                                </div>
                                <div className="space-y-1">
                                    <Label htmlFor="inv-status" autofilled={auto.isFilled('invoice_status')}>
                                        Payment Status
                                    </Label>
                                    <Select
                                        id="inv-status"
                                        className={auto.mark('invoice_status')}
                                        value={form.data.invoice_status}
                                        onChange={(e) => edit('invoice_status', e.target.value)}
                                    >
                                        <option value="">None</option>
                                        <option value="unpaid">Unpaid</option>
                                        <option value="paid">Paid</option>
                                        <option value="reimbursed">Reimbursed</option>
                                    </Select>
                                </div>
                                <div className="space-y-1">
                                    <Label htmlFor="inv-date" autofilled={auto.isFilled('invoice_date')}>
                                        Invoice Date
                                    </Label>
                                    <Input
                                        id="inv-date"
                                        type="date"
                                        className={auto.mark('invoice_date')}
                                        value={form.data.invoice_date}
                                        onChange={(e) => edit('invoice_date', e.target.value)}
                                    />
                                </div>
                                <div className="space-y-1">
                                    <Label htmlFor="inv-due" autofilled={auto.isFilled('invoice_due_date')}>
                                        Due Date
                                    </Label>
                                    <Input
                                        id="inv-due"
                                        type="date"
                                        className={auto.mark('invoice_due_date')}
                                        value={form.data.invoice_due_date}
                                        onChange={(e) => edit('invoice_due_date', e.target.value)}
                                    />
                                </div>
                                <div className="space-y-1">
                                    <Label htmlFor="inv-currency" autofilled={auto.isFilled('invoice_currency')}>
                                        Currency
                                    </Label>
                                    <Input
                                        id="inv-currency"
                                        className={auto.mark('invoice_currency')}
                                        value={form.data.invoice_currency}
                                        onChange={(e) => edit('invoice_currency', e.target.value)}
                                    />
                                </div>
                            </div>
                        )}
                    </div>

                    <div className="flex justify-end gap-2 pt-2">
                        <Button type="button" variant="outline" onClick={closeNewDocument}>
                            Cancel
                        </Button>
                        <Button type="submit" variant="primary" disabled={form.processing}>
                            {form.processing ? 'Saving...' : 'Create Document'}
                        </Button>
                    </div>
                </form>
            </Dialog>

            {showScan && (
                <ScanDialog
                    profileId={profile.id}
                    onReady={fillFromScan}
                    onClose={() => setShowScan(false)}
                    onUploadInstead={() => {
                        setShowScan(false);
                        openNewDocument();
                    }}
                />
            )}
        </AppLayout>
    );
}
