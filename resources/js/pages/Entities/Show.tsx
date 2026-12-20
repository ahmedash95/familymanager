import { Head, Link, router, useForm } from '@inertiajs/react';
import {
    Calendar,
    Download,
    Edit3,
    ExternalLink,
    FileText,
    Image as ImageIcon,
    Pin,
    Plus,
    Receipt,
    ScanLine,
    Trash2,
    Upload,
} from 'lucide-react';
import { useState, type FormEvent } from 'react';
import { ScanAttachment } from '@/components/scan/ScanAttachment';
import { ScanDialog } from '@/components/scan/ScanDialog';
import { useScanAutofill } from '@/components/scan/useScanAutofill';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Dialog } from '@/components/ui/dialog';
import { Input, Label, Select, Textarea } from '@/components/ui/input';
import { AppLayout } from '@/layouts/AppLayout';
import {
    formatBytes,
    type Category,
    type DocumentEntity,
    type DocumentVersion,
    type Profile,
    type Scan,
    type Tag,
} from '@/types';

type NewVersion = {
    file: File | null;
    scan_id: number | null;
    label: string;
    status: string;
    is_companion: boolean;
    supersede_previous: boolean;
    issued_on: string;
    expires_on: string;
    notes: string;
    tag_ids: number[];
    invoice_vendor: string;
    invoice_number: string;
    invoice_date: string;
    invoice_due_date: string;
    invoice_amount: string;
    invoice_currency: string;
    invoice_status: string;
};

const EMPTY_VERSION: NewVersion = {
    file: null,
    scan_id: null,
    label: '',
    status: 'current',
    is_companion: false,
    supersede_previous: true,
    issued_on: '',
    expires_on: '',
    notes: '',
    tag_ids: [],
    invoice_vendor: '',
    invoice_number: '',
    invoice_date: '',
    invoice_due_date: '',
    invoice_amount: '',
    invoice_currency: 'EUR',
    invoice_status: '',
};

interface EntityShowProps {
    entity: DocumentEntity;
    categoryPath: string[];
    allProfiles: Profile[];
    allCategories: Category[];
    allTags: Tag[];
}

export default function EntityShow({ entity, categoryPath, allProfiles, allCategories, allTags }: EntityShowProps) {
    const [showUpload, setShowUpload] = useState(false);
    const [showEdit, setShowEdit] = useState(false);
    const [showUploadInvoice, setShowUploadInvoice] = useState(false);

    const versions = [...(entity.versions || [])].sort((a, b) => {
        if (a.status === 'current' && b.status !== 'current') return -1;
        if (b.status === 'current' && a.status !== 'current') return 1;
        const dateA = a.issued_on || a.created_at;
        const dateB = b.issued_on || b.created_at;
        return dateB.localeCompare(dateA);
    });
    const primaryVersions = versions.filter((v) => !v.is_companion);
    const companions = versions.filter((v) => v.is_companion);
    const defaultVersion = primaryVersions.find((v) => v.status === 'current') || primaryVersions[0] || companions[0];
    const [selectedVersionId, setSelectedVersionId] = useState<number | null>(defaultVersion?.id ?? null);
    const activeVersion = versions.find((v) => v.id === selectedVersionId) || defaultVersion;

    const uploadForm = useForm<NewVersion>(EMPTY_VERSION);
    const auto = useScanAutofill(EMPTY_VERSION);
    const [showScan, setShowScan] = useState(false);

    const editForm = useForm<{
        primary_profile_id: number;
        category_id: string;
        title: string;
        description: string;
        is_pinned: boolean;
        secondary_profile_ids: number[];
        tag_ids: number[];
    }>({
        primary_profile_id: entity.primary_profile_id,
        category_id: entity.category_id ? String(entity.category_id) : '',
        title: entity.title,
        description: entity.description || '',
        is_pinned: entity.is_pinned,
        secondary_profile_ids: (entity.secondary_profiles || []).map((p) => p.id),
        tag_ids: (entity.tags || []).map((t) => t.id),
    });

    function toggleId(list: number[], id: number): number[] {
        return list.includes(id) ? list.filter((x) => x !== id) : [...list, id];
    }

    function editVersion<K extends keyof NewVersion>(field: K, value: NewVersion[K]) {
        auto.touch(field);
        uploadForm.setData((data) => ({ ...data, [field]: value }));
    }

    function closeUpload() {
        if (!auto.scan) {
            setShowUpload(false);
        } else if (auto.discard()) {
            uploadForm.reset();
            setShowUpload(false);
        }
    }

    function fillFromScan(scan: Scan) {
        const s = scan.suggestions ?? {};
        const data = auto.attach(scan, uploadForm.data, {
            label: s.label,
            issued_on: s.issued_on,
            expires_on: s.expires_on,
            tag_ids: s.tag_ids,
            invoice_vendor: s.invoice_vendor,
            invoice_number: s.invoice_number,
            invoice_date: s.invoice_date,
            invoice_due_date: s.invoice_due_date,
            invoice_amount: s.invoice_amount,
            invoice_currency: s.invoice_currency,
        });
        uploadForm.setData({ ...data, file: null, scan_id: scan.id });
        if (s.invoice_vendor || s.invoice_number || s.invoice_amount || s.invoice_date || s.invoice_due_date) {
            setShowUploadInvoice(true);
        }
        setShowScan(false);
        setShowUpload(true);
    }

    function submitUpload(e: FormEvent) {
        e.preventDefault();
        uploadForm.post(`/documents/${entity.id}/versions`, {
            forceFormData: true,
            onSuccess: () => {
                setShowUpload(false);
                auto.detach();
                uploadForm.reset();
            },
        });
    }

    function submitEdit(e: FormEvent) {
        e.preventDefault();
        editForm.patch(`/documents/${entity.id}`, {
            onSuccess: () => setShowEdit(false),
        });
    }

    return (
        <AppLayout title={entity.title} wide>
            <Head title={entity.title} />

            <div className="space-y-6">
                <div className="flex flex-wrap items-start justify-between gap-4">
                    <div className="min-w-0 flex-1 space-y-1.5">
                        <div className="flex flex-wrap items-center gap-1.5 text-xs text-slate-500">
                            {entity.primary_profile && (
                                <Link
                                    href={`/profiles/${entity.primary_profile.id}`}
                                    className="font-medium text-blue-600 hover:underline"
                                >
                                    {entity.primary_profile.name}
                                </Link>
                            )}
                            {categoryPath.map((seg) => (
                                <span key={seg}>/ {seg}</span>
                            ))}
                        </div>
                        <div className="flex flex-wrap items-center gap-2.5">
                            <h2 className="min-w-0 break-words text-xl font-semibold tracking-tight text-slate-900 sm:text-2xl">
                                {entity.title}
                            </h2>
                            {entity.is_pinned && (
                                <Badge variant="info" className="shrink-0">
                                    <Pin className="h-3 w-3" /> Pinned
                                </Badge>
                            )}
                        </div>
                        {entity.description && <p className="max-w-3xl text-sm text-slate-600">{entity.description}</p>}

                        <div className="flex flex-wrap items-center gap-2 pt-1">
                            {entity.secondary_profiles && entity.secondary_profiles.length > 0 && (
                                <div className="flex flex-wrap items-center gap-1.5 text-xs text-slate-500">
                                    <span>Also on:</span>
                                    {entity.secondary_profiles.map((p) => (
                                        <Link key={p.id} href={`/profiles/${p.id}`}>
                                            <Badge variant="outline" className="hover:bg-slate-50">
                                                {p.name}
                                            </Badge>
                                        </Link>
                                    ))}
                                </div>
                            )}
                            {entity.tags?.map((t) => (
                                <Link key={t.id} href={`/tags/${t.id}`}>
                                    <Badge variant="secondary" className="hover:bg-slate-200">
                                        #{t.name}
                                    </Badge>
                                </Link>
                            ))}
                        </div>
                    </div>

                    <div className="flex w-full items-center gap-2 sm:w-auto sm:shrink-0">
                        <Button variant="primary" className="flex-1 sm:flex-none" onClick={() => setShowUpload(true)}>
                            <Plus className="h-4 w-4" />
                            <span className="sm:hidden">Upload</span>
                            <span className="hidden sm:inline">Upload Version / Photo</span>
                        </Button>
                        <Button variant="outline" className="flex-1 sm:flex-none" onClick={() => setShowScan(true)}>
                            <ScanLine className="h-4 w-4" />
                            <span className="sm:hidden">Scan</span>
                            <span className="hidden sm:inline">Scan document</span>
                        </Button>
                        <Button variant="outline" className="flex-1 sm:flex-none" onClick={() => setShowEdit(true)}>
                            <Edit3 className="h-4 w-4" />
                            <span className="sm:hidden">Edit</span>
                            <span className="hidden sm:inline">Edit Details</span>
                        </Button>
                        <Button
                            variant="outline"
                            size="icon"
                            title="Delete document"
                            onClick={() => {
                                if (confirm(`Delete "${entity.title}" and all its stored files?`)) {
                                    router.delete(`/documents/${entity.id}`);
                                }
                            }}
                        >
                            <Trash2 className="h-4 w-4 text-slate-500 hover:text-red-600" />
                        </Button>
                    </div>
                </div>

                <div className="grid grid-cols-1 items-start gap-6 lg:grid-cols-[380px_minmax(0,1fr)] xl:grid-cols-[420px_minmax(0,1fr)]">
                    <div className="space-y-5">
                        {activeVersion && (
                            <Card>
                                <CardHeader className="border-b border-slate-100">
                                    <CardTitle>File Details</CardTitle>
                                </CardHeader>
                                <CardContent className="space-y-4 pt-4 text-xs">
                                    <div className="space-y-2">
                                        <MetaRow label="Filename" value={activeVersion.original_filename} />
                                        <MetaRow label="Size" value={formatBytes(activeVersion.file_size)} />
                                        <MetaRow label="Type" value={activeVersion.mime_type} />
                                        <MetaRow label="OCR" value={activeVersion.ocr_status} />
                                        {activeVersion.issued_on && (
                                            <MetaRow label="Issued" value={activeVersion.issued_on} />
                                        )}
                                        {activeVersion.expires_on && (
                                            <MetaRow label="Expires" value={activeVersion.expires_on} />
                                        )}
                                    </div>

                                    <div className="border-t border-slate-100 pt-3">
                                        <p className="text-[11px] text-slate-400">On-disk path</p>
                                        <p className="mt-0.5 break-all font-mono text-[11px] text-slate-600">
                                            {activeVersion.storage_path}
                                        </p>
                                    </div>

                                    {(activeVersion.invoice_vendor || activeVersion.invoice_amount) && (
                                        <div className="space-y-2 rounded-lg border border-blue-100 bg-blue-50/40 p-3">
                                            <p className="flex items-center gap-1.5 font-semibold text-slate-900">
                                                <Receipt className="h-3.5 w-3.5 text-blue-600" />
                                                Invoice
                                            </p>
                                            {activeVersion.invoice_vendor && (
                                                <MetaRow label="Vendor" value={activeVersion.invoice_vendor} />
                                            )}
                                            {activeVersion.invoice_number && (
                                                <MetaRow label="Invoice #" value={activeVersion.invoice_number} />
                                            )}
                                            {activeVersion.invoice_amount && (
                                                <MetaRow
                                                    label="Amount"
                                                    value={`${activeVersion.invoice_amount} ${activeVersion.invoice_currency || 'EUR'}`}
                                                />
                                            )}
                                            {activeVersion.invoice_due_date && (
                                                <MetaRow label="Due date" value={activeVersion.invoice_due_date} />
                                            )}
                                            {activeVersion.invoice_status && (
                                                <MetaRow label="Status" value={activeVersion.invoice_status} />
                                            )}
                                        </div>
                                    )}

                                    {activeVersion.notes && (
                                        <div className="space-y-1 border-t border-slate-100 pt-3">
                                            <p className="font-semibold text-slate-900">Notes</p>
                                            <p className="leading-relaxed text-slate-600">{activeVersion.notes}</p>
                                        </div>
                                    )}
                                </CardContent>
                            </Card>
                        )}

                        {companions.length > 0 && (
                            <Card>
                                <CardHeader className="border-b border-slate-100">
                                    <div className="flex items-center gap-2">
                                        <ImageIcon className="h-4 w-4 text-blue-600" />
                                        <CardTitle>Companion Attachments ({companions.length})</CardTitle>
                                    </div>
                                </CardHeader>
                                <CardContent className="space-y-3 pt-4">
                                    {companions.map((c) => {
                                        const isSelected = activeVersion?.id === c.id;
                                        return (
                                            <div
                                                key={c.id}
                                                onClick={() => setSelectedVersionId(c.id)}
                                                className={`cursor-pointer rounded-lg border p-3 transition-colors ${
                                                    isSelected
                                                        ? 'border-blue-400 bg-blue-50/40'
                                                        : 'border-slate-200 hover:border-slate-300 hover:bg-slate-50'
                                                }`}
                                            >
                                                <div className="flex items-center gap-3">
                                                    {c.mime_type.startsWith('image/') && (
                                                        <img
                                                            src={`/versions/${c.id}/preview`}
                                                            alt={c.label || c.original_filename}
                                                            className="h-14 w-12 shrink-0 rounded border border-slate-200 bg-slate-100 object-cover"
                                                        />
                                                    )}
                                                    <div className="min-w-0 flex-1">
                                                        <p className="truncate text-sm font-medium text-slate-900">
                                                            {c.label || c.original_filename}
                                                        </p>
                                                        <p className="text-xs text-slate-500">
                                                            {formatBytes(c.file_size)}
                                                            {c.issued_on ? ` · ${c.issued_on}` : ''}
                                                        </p>
                                                        <div className="mt-1 flex items-center gap-4 sm:mt-1.5 sm:gap-3">
                                                            <a
                                                                href={`/versions/${c.id}/download`}
                                                                onClick={(e) => e.stopPropagation()}
                                                                className="inline-flex items-center gap-1 py-1 text-xs font-medium text-blue-600 hover:underline"
                                                            >
                                                                <Download className="h-3 w-3" />
                                                                Download
                                                            </a>
                                                            <button
                                                                type="button"
                                                                onClick={(e) => {
                                                                    e.stopPropagation();
                                                                    if (
                                                                        confirm(
                                                                            `Delete "${c.label || c.original_filename}"?`,
                                                                        )
                                                                    ) {
                                                                        router.delete(`/versions/${c.id}`);
                                                                    }
                                                                }}
                                                                className="py-1 text-xs text-slate-400 hover:text-red-600"
                                                            >
                                                                Remove
                                                            </button>
                                                        </div>
                                                    </div>
                                                </div>
                                            </div>
                                        );
                                    })}
                                </CardContent>
                            </Card>
                        )}

                        <Card>
                            <CardHeader className="border-b border-slate-100">
                                <CardTitle>Version History ({primaryVersions.length})</CardTitle>
                            </CardHeader>
                            <CardContent className="divide-y divide-slate-100 pt-2">
                                {primaryVersions.length === 0 ? (
                                    <p className="py-4 text-sm text-slate-500">No versions uploaded yet.</p>
                                ) : (
                                    primaryVersions.map((v) => {
                                        const isSelected = activeVersion?.id === v.id;
                                        return (
                                            <div
                                                key={v.id}
                                                onClick={() => setSelectedVersionId(v.id)}
                                                className={`-mx-2 my-1 cursor-pointer rounded-lg px-2 py-2.5 transition-colors ${
                                                    isSelected ? 'bg-blue-50/70' : 'hover:bg-slate-50'
                                                }`}
                                            >
                                                <div className="flex items-start justify-between gap-2">
                                                    <div className="min-w-0 flex-1 space-y-1">
                                                        <div className="flex flex-wrap items-center gap-1.5">
                                                            <span className="break-words text-sm font-medium text-slate-900">
                                                                {v.label || v.original_filename}
                                                            </span>
                                                            <StatusBadge status={v.status} />
                                                        </div>
                                                        <div className="flex flex-wrap items-center gap-x-2.5 gap-y-0.5 text-xs text-slate-500">
                                                            <span>{formatBytes(v.file_size)}</span>
                                                            {v.issued_on && <span>Issued {v.issued_on}</span>}
                                                            {v.expires_on && (
                                                                <span className="inline-flex items-center gap-1 text-amber-700">
                                                                    <Calendar className="h-3 w-3" /> {v.expires_on}
                                                                </span>
                                                            )}
                                                        </div>
                                                        {v.tags && v.tags.length > 0 && (
                                                            <div className="flex flex-wrap gap-1 pt-0.5">
                                                                {v.tags.map((t) => (
                                                                    <Link
                                                                        key={t.id}
                                                                        href={`/tags/${t.id}`}
                                                                        onClick={(e) => e.stopPropagation()}
                                                                    >
                                                                        <Badge variant="outline">#{t.name}</Badge>
                                                                    </Link>
                                                                ))}
                                                            </div>
                                                        )}
                                                    </div>
                                                    <div className="flex shrink-0 items-center gap-1">
                                                        <a
                                                            href={`/versions/${v.id}/download`}
                                                            onClick={(e) => e.stopPropagation()}
                                                            title="Download"
                                                            className="inline-flex h-9 w-9 items-center justify-center rounded-md border border-slate-200 bg-white text-slate-600 hover:bg-slate-50 sm:h-7 sm:w-7"
                                                        >
                                                            <Download className="h-3.5 w-3.5" />
                                                        </a>
                                                        <Button
                                                            variant="ghost"
                                                            size="icon"
                                                            className="h-9 w-9 sm:h-7 sm:w-7"
                                                            aria-label="Delete version"
                                                            onClick={(e) => {
                                                                e.stopPropagation();
                                                                if (
                                                                    confirm(
                                                                        `Delete version "${v.label || v.original_filename}"?`,
                                                                    )
                                                                ) {
                                                                    router.delete(`/versions/${v.id}`);
                                                                }
                                                            }}
                                                        >
                                                            <Trash2 className="h-3.5 w-3.5 text-slate-400 hover:text-red-600" />
                                                        </Button>
                                                    </div>
                                                </div>
                                            </div>
                                        );
                                    })
                                )}
                            </CardContent>
                        </Card>
                    </div>

                    <div className="order-first min-w-0 lg:sticky lg:top-20 lg:order-none">
                        {activeVersion ? (
                            <Card className="flex flex-col overflow-hidden">
                                <CardHeader className="flex-row items-center justify-between gap-3 border-b border-slate-100 px-4 py-3 sm:px-5 sm:py-4">
                                    <div className="flex min-w-0 flex-1 items-center gap-2">
                                        <FileText className="h-4 w-4 shrink-0 text-blue-600" />
                                        <CardTitle className="truncate">
                                            {activeVersion.label || activeVersion.original_filename}
                                        </CardTitle>
                                        <StatusBadge status={activeVersion.status} />
                                    </div>
                                    <div className="flex shrink-0 items-center gap-2">
                                        <a
                                            href={`/versions/${activeVersion.id}/preview`}
                                            target="_blank"
                                            rel="noreferrer"
                                            aria-label="Open in new tab"
                                            className="inline-flex h-9 items-center gap-1.5 rounded-md border border-slate-200 bg-white px-2.5 text-xs font-medium text-slate-700 hover:bg-slate-50 sm:h-8"
                                        >
                                            <ExternalLink className="h-4 w-4 sm:h-3.5 sm:w-3.5" />
                                            Open
                                        </a>
                                        <a
                                            href={`/versions/${activeVersion.id}/download`}
                                            aria-label="Download"
                                            className="inline-flex h-9 w-9 items-center justify-center gap-1.5 rounded-md bg-slate-900 text-xs font-medium text-white hover:bg-slate-800 sm:h-8 sm:w-auto sm:px-2.5"
                                        >
                                            <Download className="h-4 w-4 sm:h-3.5 sm:w-3.5" />
                                            <span className="hidden sm:inline">Download</span>
                                        </a>
                                    </div>
                                </CardHeader>
                                <div className="h-[62dvh] min-h-80 bg-slate-50 lg:h-[calc(100vh-13rem)] lg:min-h-[560px]">
                                    <VersionPreview version={activeVersion} />
                                </div>
                            </Card>
                        ) : (
                            <Card>
                                <CardContent className="flex h-96 flex-col items-center justify-center gap-2 text-slate-400">
                                    <FileText className="h-9 w-9" />
                                    <p className="text-sm">
                                        No files uploaded yet. Click &ldquo;Upload Version / Photo&rdquo;.
                                    </p>
                                </CardContent>
                            </Card>
                        )}
                    </div>
                </div>
            </div>

            <Dialog
                open={showUpload}
                onClose={closeUpload}
                title="Upload New Version or Companion File"
                description="Add a renewal scan, archived version, or companion file (such as a biometric passport photo)."
                className="max-w-xl"
            >
                <form onSubmit={submitUpload} className="space-y-4">
                    <div className="rounded-lg border border-dashed border-slate-300 bg-slate-50 p-4">
                        {auto.scan ? (
                            <ScanAttachment
                                scan={auto.scan}
                                filled={auto.hasFilled}
                                error={uploadForm.errors.scan_id}
                            />
                        ) : (
                            <>
                                <Label htmlFor="ver-file" className="mb-1.5 flex items-center gap-1.5">
                                    <Upload className="h-3.5 w-3.5 text-slate-500" />
                                    Choose File
                                </Label>
                                <input
                                    id="ver-file"
                                    type="file"
                                    required
                                    onChange={(e) => editVersion('file', e.target.files?.[0] || null)}
                                    className="block w-full text-xs text-slate-600 file:mr-3 file:rounded-md file:border-0 file:bg-slate-900 file:px-3 file:py-2 file:text-xs file:font-medium file:text-white sm:file:py-1.5"
                                />
                                {uploadForm.errors.file && (
                                    <p className="mt-1 text-xs text-red-600">{uploadForm.errors.file}</p>
                                )}
                            </>
                        )}
                    </div>

                    <div className="grid grid-cols-2 gap-3">
                        <div className="space-y-1">
                            <Label htmlFor="ver-label" autofilled={auto.isFilled('label')}>
                                Label
                            </Label>
                            <Input
                                id="ver-label"
                                className={auto.mark('label')}
                                value={uploadForm.data.label}
                                onChange={(e) => editVersion('label', e.target.value)}
                                placeholder="e.g. 2027 Renewal, Passport Photo"
                            />
                        </div>
                        <div className="space-y-1">
                            <Label htmlFor="ver-status" autofilled={auto.isFilled('status')}>
                                Lifecycle Status
                            </Label>
                            <Select
                                id="ver-status"
                                className={auto.mark('status')}
                                value={uploadForm.data.status}
                                onChange={(e) => editVersion('status', e.target.value)}
                            >
                                <option value="current">Current</option>
                                <option value="expired">Expired</option>
                                <option value="superseded">Superseded</option>
                                <option value="archived">Archived</option>
                            </Select>
                        </div>
                    </div>

                    <div className="flex flex-col gap-3 text-sm text-slate-700 sm:flex-row sm:flex-wrap sm:gap-4 sm:text-xs">
                        <label className="flex items-center gap-2">
                            <input
                                type="checkbox"
                                checked={uploadForm.data.is_companion}
                                onChange={(e) => editVersion('is_companion', e.target.checked)}
                                className="rounded border-slate-300"
                            />
                            Companion attachment (e.g., passport photo)
                        </label>
                        {!uploadForm.data.is_companion && uploadForm.data.status === 'current' && (
                            <label className="flex items-center gap-2">
                                <input
                                    type="checkbox"
                                    checked={uploadForm.data.supersede_previous}
                                    onChange={(e) => editVersion('supersede_previous', e.target.checked)}
                                    className="rounded border-slate-300"
                                />
                                Mark previous current version as Superseded
                            </label>
                        )}
                    </div>

                    <div className="grid grid-cols-2 gap-3">
                        <div className="space-y-1">
                            <Label htmlFor="ver-issued" autofilled={auto.isFilled('issued_on')}>
                                Issued On
                            </Label>
                            <Input
                                id="ver-issued"
                                type="date"
                                className={auto.mark('issued_on')}
                                value={uploadForm.data.issued_on}
                                onChange={(e) => editVersion('issued_on', e.target.value)}
                            />
                        </div>
                        <div className="space-y-1">
                            <Label htmlFor="ver-expires" autofilled={auto.isFilled('expires_on')}>
                                Expires On
                            </Label>
                            <Input
                                id="ver-expires"
                                type="date"
                                className={auto.mark('expires_on')}
                                value={uploadForm.data.expires_on}
                                onChange={(e) => editVersion('expires_on', e.target.value)}
                            />
                        </div>
                    </div>

                    {allTags.length > 0 && (
                        <div className="space-y-1.5">
                            <Label autofilled={auto.isFilled('tag_ids')}>Version-specific tags (optional)</Label>
                            <div className="flex flex-wrap gap-1.5">
                                {allTags.map((t) => {
                                    const selected = uploadForm.data.tag_ids.includes(t.id);
                                    return (
                                        <button
                                            key={t.id}
                                            type="button"
                                            onClick={() =>
                                                editVersion('tag_ids', toggleId(uploadForm.data.tag_ids, t.id))
                                            }
                                            className={`rounded-full px-3 py-1.5 text-xs font-medium sm:px-2.5 sm:py-0.5 ${
                                                selected ? 'bg-blue-600 text-white' : 'bg-slate-100 text-slate-700'
                                            }`}
                                        >
                                            #{t.name}
                                        </button>
                                    );
                                })}
                            </div>
                        </div>
                    )}

                    <div className="space-y-1">
                        <Label htmlFor="ver-notes" autofilled={auto.isFilled('notes')}>
                            Notes
                        </Label>
                        <Textarea
                            id="ver-notes"
                            className={auto.mark('notes')}
                            value={uploadForm.data.notes}
                            onChange={(e) => editVersion('notes', e.target.value)}
                        />
                    </div>

                    <div className="border-t border-slate-100 pt-2">
                        <button
                            type="button"
                            onClick={() => setShowUploadInvoice((v) => !v)}
                            className="py-1 text-sm font-medium text-blue-600 hover:underline sm:py-0 sm:text-xs"
                        >
                            {showUploadInvoice ? '− Hide invoice fields' : '+ Add invoice fields'}
                        </button>
                        {showUploadInvoice && (
                            <div className="mt-3 grid grid-cols-2 gap-3">
                                <div className="space-y-1">
                                    <Label htmlFor="ver-inv-vendor" autofilled={auto.isFilled('invoice_vendor')}>
                                        Vendor
                                    </Label>
                                    <Input
                                        id="ver-inv-vendor"
                                        className={auto.mark('invoice_vendor')}
                                        value={uploadForm.data.invoice_vendor}
                                        onChange={(e) => editVersion('invoice_vendor', e.target.value)}
                                    />
                                </div>
                                <div className="space-y-1">
                                    <Label htmlFor="ver-inv-number" autofilled={auto.isFilled('invoice_number')}>
                                        Invoice #
                                    </Label>
                                    <Input
                                        id="ver-inv-number"
                                        className={auto.mark('invoice_number')}
                                        value={uploadForm.data.invoice_number}
                                        onChange={(e) => editVersion('invoice_number', e.target.value)}
                                    />
                                </div>
                                <div className="space-y-1">
                                    <Label htmlFor="ver-inv-amount" autofilled={auto.isFilled('invoice_amount')}>
                                        Amount
                                    </Label>
                                    <Input
                                        id="ver-inv-amount"
                                        className={auto.mark('invoice_amount')}
                                        value={uploadForm.data.invoice_amount}
                                        onChange={(e) => editVersion('invoice_amount', e.target.value)}
                                    />
                                </div>
                                <div className="space-y-1">
                                    <Label htmlFor="ver-inv-currency" autofilled={auto.isFilled('invoice_currency')}>
                                        Currency
                                    </Label>
                                    <Input
                                        id="ver-inv-currency"
                                        className={auto.mark('invoice_currency')}
                                        value={uploadForm.data.invoice_currency}
                                        onChange={(e) => editVersion('invoice_currency', e.target.value)}
                                    />
                                </div>
                                <div className="space-y-1">
                                    <Label htmlFor="ver-inv-date" autofilled={auto.isFilled('invoice_date')}>
                                        Invoice Date
                                    </Label>
                                    <Input
                                        id="ver-inv-date"
                                        type="date"
                                        className={auto.mark('invoice_date')}
                                        value={uploadForm.data.invoice_date}
                                        onChange={(e) => editVersion('invoice_date', e.target.value)}
                                    />
                                </div>
                                <div className="space-y-1">
                                    <Label htmlFor="ver-inv-due_date" autofilled={auto.isFilled('invoice_due_date')}>
                                        Due Date
                                    </Label>
                                    <Input
                                        id="ver-inv-due_date"
                                        type="date"
                                        className={auto.mark('invoice_due_date')}
                                        value={uploadForm.data.invoice_due_date}
                                        onChange={(e) => editVersion('invoice_due_date', e.target.value)}
                                    />
                                </div>
                                <div className="space-y-1">
                                    <Label htmlFor="ver-inv-status" autofilled={auto.isFilled('invoice_status')}>
                                        Status
                                    </Label>
                                    <Select
                                        id="ver-inv-status"
                                        className={auto.mark('invoice_status')}
                                        value={uploadForm.data.invoice_status}
                                        onChange={(e) => editVersion('invoice_status', e.target.value)}
                                    >
                                        <option value="">None</option>
                                        <option value="unpaid">Unpaid</option>
                                        <option value="paid">Paid</option>
                                        <option value="reimbursed">Reimbursed</option>
                                    </Select>
                                </div>
                            </div>
                        )}
                    </div>

                    <div className="flex justify-end gap-2 pt-2">
                        <Button type="button" variant="outline" onClick={closeUpload}>
                            Cancel
                        </Button>
                        <Button type="submit" variant="primary" disabled={uploadForm.processing}>
                            {uploadForm.processing ? 'Uploading...' : 'Upload Version'}
                        </Button>
                    </div>
                </form>
            </Dialog>

            {showScan && (
                <ScanDialog
                    entityId={entity.id}
                    onReady={fillFromScan}
                    onClose={() => setShowScan(false)}
                    onUploadInstead={() => {
                        setShowScan(false);
                        setShowUpload(true);
                    }}
                />
            )}

            <Dialog
                open={showEdit}
                onClose={() => setShowEdit(false)}
                title="Edit Document Details"
                className="max-w-xl"
            >
                <form onSubmit={submitEdit} className="space-y-4">
                    <div className="space-y-1">
                        <Label htmlFor="edit-title">Title</Label>
                        <Input
                            id="edit-title"
                            value={editForm.data.title}
                            onChange={(e) => editForm.setData('title', e.target.value)}
                            required
                        />
                    </div>
                    <div className="grid grid-cols-2 gap-3">
                        <div className="space-y-1">
                            <Label htmlFor="edit-profile">Primary Profile</Label>
                            <Select
                                id="edit-profile"
                                value={String(editForm.data.primary_profile_id)}
                                onChange={(e) => editForm.setData('primary_profile_id', Number(e.target.value))}
                            >
                                {allProfiles.map((p) => (
                                    <option key={p.id} value={p.id}>
                                        {p.name}
                                    </option>
                                ))}
                            </Select>
                        </div>
                        <div className="space-y-1">
                            <Label htmlFor="edit-cat">Category</Label>
                            <Select
                                id="edit-cat"
                                value={editForm.data.category_id}
                                onChange={(e) => editForm.setData('category_id', e.target.value)}
                            >
                                <option value="">Uncategorized</option>
                                {allCategories.map((c) => (
                                    <option key={c.id} value={c.id}>
                                        {c.parent_id ? '↳ ' : ''}
                                        {c.name}
                                    </option>
                                ))}
                            </Select>
                        </div>
                    </div>
                    <label className="flex items-center gap-2 text-sm font-medium text-slate-700 sm:text-xs">
                        <input
                            type="checkbox"
                            checked={editForm.data.is_pinned}
                            onChange={(e) => editForm.setData('is_pinned', e.target.checked)}
                            className="rounded border-slate-300"
                        />
                        Pin this document to the top of its profile
                    </label>
                    <div className="space-y-1">
                        <Label htmlFor="edit-desc">Description</Label>
                        <Textarea
                            id="edit-desc"
                            value={editForm.data.description}
                            onChange={(e) => editForm.setData('description', e.target.value)}
                        />
                    </div>
                    <div className="space-y-1.5">
                        <Label>Secondary Profiles</Label>
                        <div className="flex flex-wrap gap-1.5">
                            {allProfiles
                                .filter((p) => p.id !== editForm.data.primary_profile_id)
                                .map((p) => {
                                    const selected = editForm.data.secondary_profile_ids.includes(p.id);
                                    return (
                                        <button
                                            key={p.id}
                                            type="button"
                                            onClick={() =>
                                                editForm.setData(
                                                    'secondary_profile_ids',
                                                    toggleId(editForm.data.secondary_profile_ids, p.id),
                                                )
                                            }
                                            className={`rounded-full px-3 py-1.5 text-xs font-medium sm:px-2.5 sm:py-0.5 ${
                                                selected ? 'bg-slate-900 text-white' : 'bg-slate-100 text-slate-700'
                                            }`}
                                        >
                                            {p.name}
                                        </button>
                                    );
                                })}
                        </div>
                    </div>
                    <div className="space-y-1.5">
                        <Label>Tags</Label>
                        <div className="flex flex-wrap gap-1.5">
                            {allTags.map((t) => {
                                const selected = editForm.data.tag_ids.includes(t.id);
                                return (
                                    <button
                                        key={t.id}
                                        type="button"
                                        onClick={() =>
                                            editForm.setData('tag_ids', toggleId(editForm.data.tag_ids, t.id))
                                        }
                                        className={`rounded-full px-3 py-1.5 text-xs font-medium sm:px-2.5 sm:py-0.5 ${
                                            selected ? 'bg-blue-600 text-white' : 'bg-slate-100 text-slate-700'
                                        }`}
                                    >
                                        #{t.name}
                                    </button>
                                );
                            })}
                        </div>
                    </div>
                    <div className="flex justify-end gap-2 pt-2">
                        <Button type="button" variant="outline" onClick={() => setShowEdit(false)}>
                            Cancel
                        </Button>
                        <Button type="submit" variant="primary" disabled={editForm.processing}>
                            {editForm.processing ? 'Saving...' : 'Save Changes'}
                        </Button>
                    </div>
                </form>
            </Dialog>
        </AppLayout>
    );
}

function StatusBadge({ status }: { status: DocumentVersion['status'] }) {
    if (status === 'current') return <Badge variant="success">Current</Badge>;
    if (status === 'expired') return <Badge variant="destructive">Expired</Badge>;
    if (status === 'superseded') return <Badge variant="warning">Superseded</Badge>;
    return <Badge variant="secondary">Archived</Badge>;
}

function MetaRow({ label, value }: { label: string; value: string }) {
    return (
        <div className="flex items-center justify-between gap-3">
            <span className="shrink-0 text-slate-500">{label}</span>
            <span className="min-w-0 truncate text-right font-medium text-slate-900" title={value}>
                {value}
            </span>
        </div>
    );
}

function VersionPreview({ version }: { version: DocumentVersion }) {
    if (version.mime_type.startsWith('image/')) {
        return (
            <div className="flex h-full w-full items-center justify-center overflow-auto p-3 sm:p-6">
                <img
                    src={`/versions/${version.id}/preview`}
                    alt={version.label || version.original_filename}
                    className="max-h-full max-w-full rounded object-contain shadow-xs"
                />
            </div>
        );
    }
    if (version.mime_type === 'application/pdf') {
        return (
            <iframe
                src={`/versions/${version.id}/preview`}
                title={version.label || version.original_filename}
                className="h-full w-full border-0"
            />
        );
    }
    if (version.ocr_text) {
        return (
            <pre className="h-full overflow-auto p-4 font-mono text-[13px] leading-relaxed whitespace-pre-wrap text-slate-700 sm:p-6 sm:text-sm">
                {version.ocr_text}
            </pre>
        );
    }
    return (
        <div className="flex h-full flex-col items-center justify-center gap-2 text-slate-400">
            <FileText className="h-9 w-9" />
            <p className="px-6 text-center text-xs">
                Preview unavailable for {version.mime_type}. Use Download to open.
            </p>
        </div>
    );
}
