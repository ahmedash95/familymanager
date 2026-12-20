import { Form, Head, Link } from '@inertiajs/react';
import { Plus, Tag as TagIcon } from 'lucide-react';
import { useState } from 'react';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { Dialog } from '@/components/ui/dialog';
import { Input, Label } from '@/components/ui/input';
import { AppLayout } from '@/layouts/AppLayout';
import type { Tag } from '@/types';

export default function TagsIndex({ tags }: { tags: Tag[] }) {
    const [showNew, setShowNew] = useState(false);

    return (
        <AppLayout title="Tags">
            <Head title="Tags" />

            <div className="space-y-6">
                <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
                    <div>
                        <h2 className="text-xl font-semibold tracking-tight text-slate-900">Tags</h2>
                        <p className="text-sm text-slate-500">
                            A single document can belong to multiple tags and appear on every matching tag page across
                            the household.
                        </p>
                    </div>
                    <Button variant="primary" className="w-full shrink-0 sm:w-auto" onClick={() => setShowNew(true)}>
                        <Plus className="h-4 w-4" />
                        New Tag
                    </Button>
                </div>

                {tags.length === 0 ? (
                    <Card>
                        <CardContent className="py-10 text-center text-sm text-slate-500">
                            No tags yet. Create tags like <code>tax-2026</code>, <code>visa-application</code>, or{' '}
                            <code>reimbursement</code>.
                        </CardContent>
                    </Card>
                ) : (
                    <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 sm:gap-4 lg:grid-cols-3">
                        {tags.map((tag) => (
                            <Link key={tag.id} href={`/tags/${tag.id}`} className="group block">
                                <Card className="transition-colors group-hover:border-blue-300 group-hover:bg-blue-50/20 group-active:bg-slate-50">
                                    <CardContent className="flex items-center justify-between gap-3 py-4">
                                        <div className="flex min-w-0 items-center gap-2.5">
                                            <span
                                                className="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg text-white"
                                                style={{ backgroundColor: tag.color || '#475569' }}
                                            >
                                                <TagIcon className="h-4 w-4" />
                                            </span>
                                            <span className="truncate text-sm font-semibold text-slate-900 group-hover:text-blue-700">
                                                #{tag.name}
                                            </span>
                                        </div>
                                        <Badge variant="secondary">{tag.entity_count || 0} docs</Badge>
                                    </CardContent>
                                </Card>
                            </Link>
                        ))}
                    </div>
                )}
            </div>

            <Dialog open={showNew} onClose={() => setShowNew(false)} title="New Tag">
                <Form action="/tags" method="post" onSuccess={() => setShowNew(false)} className="space-y-4">
                    {({ errors, processing }) => (
                        <>
                            <div className="space-y-1">
                                <Label htmlFor="tag-name">Tag Name</Label>
                                <Input id="tag-name" name="name" placeholder="e.g. tax-2026, reimbursement" required />
                                {errors.name && <p className="text-xs text-red-600">{errors.name}</p>}
                            </div>
                            <div className="space-y-1">
                                <Label htmlFor="tag-color">Color</Label>
                                <Input id="tag-color" name="color" type="color" defaultValue="#0f766e" />
                            </div>
                            <div className="flex justify-end gap-2 pt-2">
                                <Button type="button" variant="outline" onClick={() => setShowNew(false)}>
                                    Cancel
                                </Button>
                                <Button type="submit" variant="primary" disabled={processing}>
                                    {processing ? 'Saving...' : 'Create Tag'}
                                </Button>
                            </div>
                        </>
                    )}
                </Form>
            </Dialog>
        </AppLayout>
    );
}
