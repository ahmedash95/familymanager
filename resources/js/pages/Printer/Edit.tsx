import { Head } from '@inertiajs/react';
import { PrinterSettingsForm } from '@/components/scan/PrinterSettingsForm';
import { Card, CardContent } from '@/components/ui/card';
import { AppLayout } from '@/layouts/AppLayout';
import type { PrinterSettings } from '@/types';

export default function PrinterEdit({ settings }: { settings: PrinterSettings }) {
    return (
        <AppLayout title="Printer">
            <Head title="Printer" />
            <div className="max-w-xl space-y-4">
                <div>
                    <h2 className="text-xl font-semibold tracking-tight text-slate-900">Printer</h2>
                    <p className="mt-1 text-sm text-slate-500">
                        The network printer used by Scan document, and what each scan starts with.
                    </p>
                </div>
                <Card>
                    <CardContent className="p-5">
                        <PrinterSettingsForm settings={settings} onSaved={() => {}} />
                    </CardContent>
                </Card>
            </div>
        </AppLayout>
    );
}
