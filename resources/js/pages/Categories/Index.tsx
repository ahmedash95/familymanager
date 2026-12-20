import { Form, Head, router } from '@inertiajs/react';
import { Folder, Plus, Trash2 } from 'lucide-react';
import { useState } from 'react';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Dialog } from '@/components/ui/dialog';
import { Input, Label, Select } from '@/components/ui/input';
import { AppLayout } from '@/layouts/AppLayout';
import type { Category } from '@/types';

export default function CategoriesIndex({ categories }: { categories: Category[] }) {
    const [showNew, setShowNew] = useState(false);

    const childrenByParent = new Map<number | null, Category[]>();
    for (const c of categories) {
        const key = c.parent_id ?? null;
        const list = childrenByParent.get(key) || [];
        list.push(c);
        childrenByParent.set(key, list);
    }

    function renderTree(parentId: number | null, depth: number) {
        const nodes = childrenByParent.get(parentId) || [];
        return nodes.map((cat) => (
            <div key={cat.id}>
                <div
                    className="flex items-center justify-between gap-3 border-b border-slate-100 py-2.5 pr-2 hover:bg-slate-50"
                    style={{ paddingLeft: `${depth * 20 + 12}px` }}
                >
                    <div className="flex min-w-0 items-start gap-2 sm:items-center">
                        <Folder className="mt-0.5 h-4 w-4 shrink-0 text-slate-400 sm:mt-0" />
                        <div className="flex min-w-0 flex-wrap items-center gap-x-2 gap-y-1">
                            <span className="min-w-0 text-sm font-medium break-words text-slate-900">{cat.name}</span>
                            <Badge variant="outline" className="text-[11px]">
                                {cat.profile_types || 'all profiles'}
                            </Badge>
                            <span className="text-xs whitespace-nowrap text-slate-400">
                                {cat.entity_count || 0} docs
                            </span>
                        </div>
                    </div>
                    <Button
                        variant="ghost"
                        size="icon"
                        onClick={() => {
                            if (confirm(`Delete category "${cat.name}"? Documents will remain uncategorized.`)) {
                                router.delete(`/categories/${cat.id}`);
                            }
                        }}
                        title="Delete category"
                        aria-label={`Delete ${cat.name}`}
                        className="shrink-0"
                    >
                        <Trash2 className="h-3.5 w-3.5 text-slate-400 hover:text-red-600" />
                    </Button>
                </div>
                {renderTree(cat.id, depth + 1)}
            </div>
        ));
    }

    return (
        <AppLayout title="Categories">
            <Head title="Categories" />

            <div className="space-y-6">
                <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
                    <div>
                        <h2 className="text-xl font-semibold tracking-tight text-slate-900">
                            Shared Nested Categories
                        </h2>
                        <p className="text-sm text-slate-500">
                            One consistent household tree, optionally scoped to specific profile types (Person,
                            Property, Vehicle, Pet).
                        </p>
                    </div>
                    <Button variant="primary" className="w-full shrink-0 sm:w-auto" onClick={() => setShowNew(true)}>
                        <Plus className="h-4 w-4" />
                        New Category
                    </Button>
                </div>

                <Card>
                    <CardHeader className="border-b border-slate-100">
                        <CardTitle>Category Tree ({categories.length})</CardTitle>
                    </CardHeader>
                    <CardContent className="p-0">
                        {categories.length === 0 ? (
                            <p className="p-5 text-sm text-slate-500">No categories yet.</p>
                        ) : (
                            <div>{renderTree(null, 0)}</div>
                        )}
                    </CardContent>
                </Card>
            </div>

            <Dialog
                open={showNew}
                onClose={() => setShowNew(false)}
                title="New Category"
                description="Nest under any existing category or leave parent empty for a top-level folder."
            >
                <Form action="/categories" method="post" onSuccess={() => setShowNew(false)} className="space-y-4">
                    {({ errors, processing }) => (
                        <>
                            <div className="space-y-1">
                                <Label htmlFor="cat-name">Category Name</Label>
                                <Input
                                    id="cat-name"
                                    name="name"
                                    placeholder="e.g. Passports, Utilities, Warranties"
                                    required
                                />
                                {errors.name && <p className="text-xs text-red-600">{errors.name}</p>}
                            </div>
                            <div className="space-y-1">
                                <Label htmlFor="cat-parent">Parent Category (optional)</Label>
                                <Select id="cat-parent" name="parent_id" defaultValue="">
                                    <option value="">None (Top-level)</option>
                                    {categories.map((c) => (
                                        <option key={c.id} value={c.id}>
                                            {c.name}
                                        </option>
                                    ))}
                                </Select>
                            </div>
                            <div className="space-y-1">
                                <Label htmlFor="cat-types">Profile Type Visibility</Label>
                                <Select id="cat-types" name="profile_types" defaultValue="">
                                    <option value="">All profiles</option>
                                    <option value="person">Family Members only</option>
                                    <option value="property">Property / Home only</option>
                                    <option value="vehicle">Vehicle only</option>
                                    <option value="pet">Pet only</option>
                                    <option value="person,property">Members &amp; Property</option>
                                </Select>
                            </div>
                            <div className="flex justify-end gap-2 pt-2">
                                <Button type="button" variant="outline" onClick={() => setShowNew(false)}>
                                    Cancel
                                </Button>
                                <Button type="submit" variant="primary" disabled={processing}>
                                    {processing ? 'Saving...' : 'Create Category'}
                                </Button>
                            </div>
                        </>
                    )}
                </Form>
            </Dialog>
        </AppLayout>
    );
}
