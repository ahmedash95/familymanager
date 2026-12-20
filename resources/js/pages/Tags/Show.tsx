import { Head, Link, router } from '@inertiajs/react';
import { Folder, Tag as TagIcon, Trash2 } from 'lucide-react';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { AppLayout } from '@/layouts/AppLayout';
import type { DocumentEntity, Tag } from '@/types';

export default function TagShow({ tag, entities }: { tag: Tag; entities: DocumentEntity[] }) {
    return (
        <AppLayout title={`#${tag.name}`}>
            <Head title={`#${tag.name}`} />

            <div className="space-y-6">
                <div className="flex items-start justify-between gap-3 sm:items-center sm:gap-4">
                    <div className="flex min-w-0 items-center gap-3">
                        <span
                            className="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl text-white"
                            style={{ backgroundColor: tag.color || '#475569' }}
                        >
                            <TagIcon className="h-5 w-5" />
                        </span>
                        <div className="min-w-0">
                            <h2 className="truncate text-xl font-semibold tracking-tight text-slate-900">
                                #{tag.name}
                            </h2>
                            <p className="text-sm text-slate-500">
                                {entities.length} linked document(s) across all profiles and categories
                            </p>
                        </div>
                    </div>
                    <Button
                        variant="outline"
                        size="sm"
                        className="shrink-0"
                        aria-label="Delete tag"
                        onClick={() => {
                            if (confirm(`Delete tag "#${tag.name}"?`)) {
                                router.delete(`/tags/${tag.id}`);
                            }
                        }}
                    >
                        <Trash2 className="h-3.5 w-3.5" />
                        <span className="hidden sm:inline">Delete Tag</span>
                    </Button>
                </div>

                {entities.length === 0 ? (
                    <Card>
                        <CardContent className="py-10 text-center text-sm text-slate-500">
                            No documents are tagged with #{tag.name} yet.
                        </CardContent>
                    </Card>
                ) : (
                    <div className="space-y-3">
                        {entities.map((entity) => (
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
                                            {entity.secondary_profiles?.map((sp) => (
                                                <Link
                                                    key={sp.id}
                                                    href={`/profiles/${sp.id}`}
                                                    className="relative hover:underline"
                                                >
                                                    + {sp.name}
                                                </Link>
                                            ))}
                                            {entity.category && (
                                                <span className="inline-flex items-center gap-1">
                                                    <Folder className="h-3.5 w-3.5 text-slate-400" />
                                                    {entity.category.name}
                                                </span>
                                            )}
                                            <span>· {entity.versions?.length || 0} version(s)</span>
                                        </div>
                                    </div>
                                    <div className="flex flex-wrap items-center gap-1.5">
                                        {entity.tags?.map((t) => (
                                            <Link key={t.id} href={`/tags/${t.id}`} className="relative">
                                                <Badge
                                                    variant={t.id === tag.id ? 'info' : 'secondary'}
                                                    className="hover:opacity-80"
                                                >
                                                    #{t.name}
                                                </Badge>
                                            </Link>
                                        ))}
                                    </div>
                                </CardContent>
                            </Card>
                        ))}
                    </div>
                )}
            </div>
        </AppLayout>
    );
}
