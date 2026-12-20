import { Form, Head } from '@inertiajs/react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Input, Label } from '@/components/ui/input';

export default function Login({ needsSetup }: { needsSetup: boolean }) {
    return (
        <div className="flex min-h-dvh items-center justify-center bg-slate-50 px-4 pt-[max(1rem,env(safe-area-inset-top))] pb-[max(1rem,env(safe-area-inset-bottom))]">
            <Head title={needsSetup ? 'Set up FamilyManager' : 'Sign in'} />
            <Card className="w-full max-w-sm">
                <CardHeader className="border-b border-slate-100">
                    <div className="mb-1 flex items-center gap-2">
                        <img src="/icon.svg" alt="" className="h-7 w-7 rounded-lg" />
                        <span className="text-sm font-semibold text-slate-900">FamilyManager</span>
                    </div>
                    <CardTitle className="text-base">
                        {needsSetup ? 'Create your household account' : 'Sign in to your household'}
                    </CardTitle>
                    <p className="text-xs text-slate-500">
                        {needsSetup
                            ? 'Single-owner self-hosted archive for your family members, assets, and documents.'
                            : 'Enter your household credentials to access profiles and documents.'}
                    </p>
                </CardHeader>
                <CardContent className="pt-5">
                    <Form action="/login" method="post" className="space-y-4">
                        {({ errors, processing }) => (
                            <>
                                {needsSetup && (
                                    <div className="space-y-1">
                                        <Label htmlFor="name">Your Name</Label>
                                        <Input
                                            id="name"
                                            name="name"
                                            placeholder="Ahmed Ammar"
                                            autoComplete="name"
                                            required
                                            autoFocus
                                        />
                                        {errors.name && <p className="text-xs text-red-600">{errors.name}</p>}
                                    </div>
                                )}

                                <div className="space-y-1">
                                    <Label htmlFor="email">Email</Label>
                                    <Input
                                        id="email"
                                        name="email"
                                        type="email"
                                        autoComplete="username"
                                        autoCapitalize="none"
                                        spellCheck={false}
                                        placeholder="ahmed@family.local"
                                        required
                                        autoFocus={!needsSetup}
                                    />
                                    {errors.email && <p className="text-xs text-red-600">{errors.email}</p>}
                                </div>

                                <div className="space-y-1">
                                    <Label htmlFor="password">Password</Label>
                                    <Input
                                        id="password"
                                        name="password"
                                        type="password"
                                        autoComplete={needsSetup ? 'new-password' : 'current-password'}
                                        required
                                    />
                                    {errors.password && <p className="text-xs text-red-600">{errors.password}</p>}
                                </div>

                                {!needsSetup && (
                                    <label className="flex items-center gap-2 py-1 text-sm text-slate-600 sm:py-0 sm:text-xs">
                                        <input
                                            type="checkbox"
                                            name="remember"
                                            value="true"
                                            defaultChecked
                                            className="rounded border-slate-300"
                                        />
                                        Keep me signed in on this device
                                    </label>
                                )}

                                <Button type="submit" variant="primary" className="w-full" disabled={processing}>
                                    {processing ? 'Signing in...' : needsSetup ? 'Create Household Account' : 'Sign In'}
                                </Button>
                            </>
                        )}
                    </Form>
                </CardContent>
            </Card>
        </div>
    );
}
