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
                <div className="flex items-center justify-between gap-4">
                    <div className="flex items-center gap-3">
                        <span
                            className="flex h-10 w-10 items-center justify-center rounded-xl text-white"
                            style={{ backgroundColor: tag.color || '#475569' }}
                        >
                            <TagIcon className="h-5 w-5" />
                        </span>
                        <div>
                            <h2 className="text-xl font-semibold tracking-tight text-slate-900">#{tag.name}</h2>
                            <p className="text-sm text-slate-500">
                                {entities.length} linked document(s) across all profiles and categories
                            </p>
                        </div>
                    </div>
                    <Button
                        variant="outline"
                        size="sm"
                        onClick={() => {
                            if (confirm(`Delete tag "#${tag.name}"?`)) {
                                router.delete(`/tags/${tag.id}`);
                            }
                        }}
                    >
                        <Trash2 className="h-3.5 w-3.5" />
                        Delete Tag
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
                            <Card key={entity.id} className="hover:border-slate-300">
                                <CardContent className="flex flex-wrap items-center justify-between gap-4 py-4">
                                    <div className="min-w-0 flex-1">
                                        <Link
                                            href={`/documents/${entity.id}`}
                                            className="block break-words text-base font-semibold text-slate-900 hover:text-blue-600"
                                        >
                                            {entity.title}
                                        </Link>
                                        <div className="mt-1 flex flex-wrap items-center gap-2 text-xs text-slate-500">
                                            {entity.primary_profile && (
                                                <Link
                                                    href={`/profiles/${entity.primary_profile.id}`}
                                                    className="font-medium text-blue-600 hover:underline"
                                                >
                                                    {entity.primary_profile.name}
                                                </Link>
                                            )}
                                            {entity.secondary_profiles?.map((sp) => (
                                                <Link
                                                    key={sp.id}
                                                    href={`/profiles/${sp.id}`}
                                                    className="hover:underline"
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
                                            <Link key={t.id} href={`/tags/${t.id}`}>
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
