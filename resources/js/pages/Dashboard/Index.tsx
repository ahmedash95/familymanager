import { Form, Head, Link } from '@inertiajs/react';
import { CalendarClock, FileText, Pin, Plus, Receipt } from 'lucide-react';
import { useState } from 'react';
import { ProfileAvatar } from '@/components/ProfileAvatar';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Dialog } from '@/components/ui/dialog';
import { Input, Label, Select, Textarea } from '@/components/ui/input';
import { AppLayout } from '@/layouts/AppLayout';
import type { DocumentEntity, DocumentVersion, Profile } from '@/types';

interface DashboardProps {
    profiles: Profile[];
    expiringVersions: DocumentVersion[];
    unpaidInvoices: DocumentVersion[];
    recentEntities: DocumentEntity[];
    stats: {
        profiles: number;
        entities: number;
        versions: number;
        unpaidInvoices: number;
    };
}

export default function DashboardIndex({
    profiles,
    expiringVersions,
    unpaidInvoices,
    recentEntities,
    stats,
}: DashboardProps) {
    const [showNewProfile, setShowNewProfile] = useState(false);

    const people = profiles.filter((p) => p.type === 'person');
    const assets = profiles.filter((p) => p.type !== 'person');

    return (
        <AppLayout title="Household">
            <Head title="Household" />

            <div className="space-y-6">
                <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
                    <div>
                        <h2 className="text-xl font-semibold tracking-tight text-slate-900">Household Directory</h2>
                        <p className="text-sm text-slate-500">
                            Browse documents by family member or household asset, track renewals, and review unpaid
                            invoices.
                        </p>
                    </div>
                    <Button variant="primary" className="w-full sm:w-auto" onClick={() => setShowNewProfile(true)}>
                        <Plus className="h-4 w-4" />
                        Add Profile
                    </Button>
                </div>

                <div className="grid grid-cols-2 gap-3 sm:grid-cols-4 sm:gap-4">
                    <StatTile label="Profiles" value={stats.profiles} />
                    <StatTile label="Document Entities" value={stats.entities} />
                    <StatTile label="Stored Versions" value={stats.versions} />
                    <StatTile
                        label="Unpaid Invoices"
                        value={stats.unpaidInvoices}
                        highlight={stats.unpaidInvoices > 0}
                    />
                </div>

                <section className="space-y-3">
                    <h3 className="text-xs font-semibold tracking-wider text-slate-500 uppercase">Family Members</h3>
                    {people.length === 0 ? (
                        <Card>
                            <CardContent className="py-6 text-sm text-slate-500">
                                No family members yet. Click &ldquo;Add Profile&rdquo; to create your first member.
                            </CardContent>
                        </Card>
                    ) : (
                        <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 sm:gap-4 lg:grid-cols-3">
                            {people.map((profile) => (
                                <ProfileCard key={profile.id} profile={profile} />
                            ))}
                        </div>
                    )}
                </section>

                <section className="space-y-3">
                    <h3 className="text-xs font-semibold tracking-wider text-slate-500 uppercase">Household Assets</h3>
                    {assets.length === 0 ? (
                        <Card>
                            <CardContent className="py-6 text-sm text-slate-500">
                                Add assets like House, Car, or Pets to keep leases, insurance, and warranties organized.
                            </CardContent>
                        </Card>
                    ) : (
                        <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 sm:gap-4 lg:grid-cols-3">
                            {assets.map((profile) => (
                                <ProfileCard key={profile.id} profile={profile} />
                            ))}
                        </div>
                    )}
                </section>

                <div className="grid grid-cols-1 gap-6 lg:grid-cols-2">
                    <Card>
                        <CardHeader className="flex-row items-center justify-between border-b border-slate-100">
                            <div className="flex items-center gap-2">
                                <CalendarClock className="h-4 w-4 text-amber-600" />
                                <CardTitle>Upcoming Expirations</CardTitle>
                            </div>
                            <Badge variant="outline">{expiringVersions.length}</Badge>
                        </CardHeader>
                        <CardContent className="divide-y divide-slate-100 pt-2">
                            {expiringVersions.length === 0 ? (
                                <p className="py-4 text-sm text-slate-500">No tracked expiry dates yet.</p>
                            ) : (
                                expiringVersions.map((v) => (
                                    <Link
                                        key={v.id}
                                        href={`/documents/${v.document_entity_id}`}
                                        className="-mx-2 flex items-center justify-between gap-3 rounded-md px-2 py-3 hover:bg-slate-50 active:bg-slate-100 sm:py-2.5"
                                    >
                                        <div className="min-w-0">
                                            <p className="truncate text-sm font-medium text-slate-900">
                                                {v.entity?.title || v.label || v.original_filename}
                                            </p>
                                            <p className="truncate text-xs text-slate-500">
                                                {v.entity?.primary_profile?.name}
                                                {v.label ? ` · ${v.label}` : ''}
                                            </p>
                                        </div>
                                        <Badge variant="warning" className="shrink-0">
                                            Expires {v.expires_on}
                                        </Badge>
                                    </Link>
                                ))
                            )}
                        </CardContent>
                    </Card>

                    <Card>
                        <CardHeader className="flex-row items-center justify-between border-b border-slate-100">
                            <div className="flex items-center gap-2">
                                <Receipt className="h-4 w-4 text-blue-600" />
                                <CardTitle>Unpaid Invoices</CardTitle>
                            </div>
                            <Badge variant="outline">{unpaidInvoices.length}</Badge>
                        </CardHeader>
                        <CardContent className="divide-y divide-slate-100 pt-2">
                            {unpaidInvoices.length === 0 ? (
                                <p className="py-4 text-sm text-slate-500">No unpaid invoices.</p>
                            ) : (
                                unpaidInvoices.map((v) => (
                                    <Link
                                        key={v.id}
                                        href={`/documents/${v.document_entity_id}`}
                                        className="-mx-2 flex items-center justify-between gap-3 rounded-md px-2 py-3 hover:bg-slate-50 active:bg-slate-100 sm:py-2.5"
                                    >
                                        <div className="min-w-0">
                                            <p className="truncate text-sm font-medium text-slate-900">
                                                {v.entity?.title || v.invoice_vendor || v.original_filename}
                                            </p>
                                            <p className="truncate text-xs text-slate-500">
                                                {v.invoice_vendor || v.entity?.primary_profile?.name}
                                                {v.invoice_due_date ? ` · Due ${v.invoice_due_date}` : ''}
                                            </p>
                                        </div>
                                        <Badge variant="destructive" className="shrink-0">
                                            {v.invoice_amount
                                                ? `${v.invoice_amount} ${v.invoice_currency || 'EUR'}`
                                                : 'Unpaid'}
                                        </Badge>
                                    </Link>
                                ))
                            )}
                        </CardContent>
                    </Card>
                </div>

                <Card>
                    <CardHeader className="flex-row items-center justify-between border-b border-slate-100">
                        <div className="flex items-center gap-2">
                            <FileText className="h-4 w-4 text-slate-500" />
                            <CardTitle>Recent Documents</CardTitle>
                        </div>
                        <Link href="/search" className="text-xs font-medium text-blue-600 hover:underline">
                            Browse all
                        </Link>
                    </CardHeader>
                    <CardContent className="divide-y divide-slate-100 pt-2">
                        {recentEntities.length === 0 ? (
                            <p className="py-4 text-sm text-slate-500">
                                No documents uploaded yet. Open a profile to add your first document.
                            </p>
                        ) : (
                            recentEntities.map((entity) => (
                                <div
                                    key={entity.id}
                                    className="relative flex flex-wrap items-center justify-between gap-x-3 gap-y-2 py-3"
                                >
                                    <div className="min-w-0">
                                        <div className="flex items-center gap-2">
                                            <Link
                                                href={`/documents/${entity.id}`}
                                                className="truncate text-sm font-medium text-slate-900 after:absolute after:inset-0 hover:text-blue-600"
                                            >
                                                {entity.title}
                                            </Link>
                                            {entity.is_pinned && <Pin className="h-3.5 w-3.5 text-blue-600" />}
                                        </div>
                                        <div className="mt-0.5 flex flex-wrap items-center gap-2 text-xs text-slate-500">
                                            {entity.primary_profile && <span>{entity.primary_profile.name}</span>}
                                            {entity.category && <span>· {entity.category.name}</span>}
                                            <span>· {entity.versions?.length || 0} version(s)</span>
                                        </div>
                                    </div>
                                    <div className="flex flex-wrap items-center gap-1.5">
                                        {entity.tags?.map((t) => (
                                            <Link key={t.id} href={`/tags/${t.id}`} className="relative">
                                                <Badge variant="secondary" className="hover:bg-slate-200">
                                                    {t.name}
                                                </Badge>
                                            </Link>
                                        ))}
                                    </div>
                                </div>
                            ))
                        )}
                    </CardContent>
                </Card>
            </div>

            <Dialog
                open={showNewProfile}
                onClose={() => setShowNewProfile(false)}
                title="Add Profile"
                description="Create a hub for a family member or household asset (House, Car, Pet)."
            >
                <Form action="/profiles" method="post" onSuccess={() => setShowNewProfile(false)} className="space-y-4">
                    {({ errors, processing }) => (
                        <>
                            <div className="space-y-1">
                                <Label htmlFor="profile-name">Name</Label>
                                <Input
                                    id="profile-name"
                                    name="name"
                                    placeholder="e.g. Ahmed, VW Golf, House"
                                    required
                                />
                                {errors.name && <p className="text-xs text-red-600">{errors.name}</p>}
                            </div>
                            <div className="grid grid-cols-2 gap-3">
                                <div className="space-y-1">
                                    <Label htmlFor="profile-type">Type</Label>
                                    <Select id="profile-type" name="type" defaultValue="person">
                                        <option value="person">Family Member</option>
                                        <option value="property">Property / Home</option>
                                        <option value="vehicle">Vehicle</option>
                                        <option value="pet">Pet</option>
                                        <option value="other">Other Asset</option>
                                    </Select>
                                </div>
                                <div className="space-y-1">
                                    <Label htmlFor="profile-color">Badge Color</Label>
                                    <Input id="profile-color" name="color" type="color" defaultValue="#2563eb" />
                                </div>
                            </div>
                            <div className="space-y-1">
                                <Label htmlFor="profile-notes">Notes (optional)</Label>
                                <Textarea id="profile-notes" name="notes" placeholder="Optional description..." />
                            </div>
                            <div className="flex justify-end gap-2 pt-2">
                                <Button type="button" variant="outline" onClick={() => setShowNewProfile(false)}>
                                    Cancel
                                </Button>
                                <Button type="submit" variant="primary" disabled={processing}>
                                    {processing ? 'Creating...' : 'Create Profile'}
                                </Button>
                            </div>
                        </>
                    )}
                </Form>
            </Dialog>
        </AppLayout>
    );
}

function ProfileCard({ profile }: { profile: Profile }) {
    return (
        <Link href={`/profiles/${profile.id}`} className="group block">
            <Card className="h-full transition-colors group-hover:border-blue-300 group-hover:bg-blue-50/20">
                <CardContent className="flex items-start gap-3.5 pt-5">
                    <ProfileAvatar profile={profile} size="lg" />
                    <div className="min-w-0 flex-1">
                        <div className="flex items-center justify-between gap-2">
                            <h4 className="truncate text-sm font-semibold text-slate-900 group-hover:text-blue-700">
                                {profile.name}
                            </h4>
                            <Badge variant="secondary">{profile.entity_count || 0} docs</Badge>
                        </div>
                        <p className="mt-0.5 text-xs capitalize text-slate-500">{profile.type}</p>
                        {profile.notes && <p className="mt-2 line-clamp-2 text-xs text-slate-500">{profile.notes}</p>}
                    </div>
                </CardContent>
            </Card>
        </Link>
    );
}

function StatTile({ label, value, highlight }: { label: string; value: number; highlight?: boolean }) {
    return (
        <Card>
            <CardContent className="pt-4 pb-4">
                <p className="text-xs font-medium text-slate-500">{label}</p>
                <p
                    className={`mt-1 text-2xl font-semibold tabular-nums ${highlight ? 'text-red-600' : 'text-slate-900'}`}
                >
                    {value}
                </p>
            </CardContent>
        </Card>
    );
}
