import { Label, Select } from '@/components/ui/input';
import type { PrinterSettings, ScanColorMode, ScanSource } from '@/types';

type Options = Pick<PrinterSettings, 'source' | 'color_mode' | 'resolution'>;

interface ScanOptionsProps {
    value: Options;
    onChange: (options: Options) => void;
    idPrefix: string;
}

export function ScanOptions({ value, onChange, idPrefix }: ScanOptionsProps) {
    const { source, color_mode, resolution } = value;
    const change = (part: Partial<Options>) => onChange({ source, color_mode, resolution, ...part });

    return (
        <div className="grid gap-3 sm:grid-cols-3">
            <div className="space-y-1">
                <Label htmlFor={`${idPrefix}-source`}>Scan from</Label>
                <Select
                    id={`${idPrefix}-source`}
                    value={source}
                    onChange={(e) => change({ source: e.target.value as ScanSource })}
                >
                    <option value="flatbed">Flatbed (glass)</option>
                    <option value="feeder">Document feeder</option>
                </Select>
            </div>
            <div className="space-y-1">
                <Label htmlFor={`${idPrefix}-color`}>Colour</Label>
                <Select
                    id={`${idPrefix}-color`}
                    value={color_mode}
                    onChange={(e) => change({ color_mode: e.target.value as ScanColorMode })}
                >
                    <option value="color">Colour</option>
                    <option value="grayscale">Grayscale</option>
                </Select>
            </div>
            <div className="space-y-1">
                <Label htmlFor={`${idPrefix}-resolution`}>Resolution</Label>
                <Select
                    id={`${idPrefix}-resolution`}
                    value={resolution}
                    onChange={(e) => change({ resolution: Number(e.target.value) })}
                >
                    {[100, 200, 300, 600].map((dpi) => (
                        <option key={dpi} value={dpi}>
                            {dpi} dpi
                        </option>
                    ))}
                </Select>
            </div>
        </div>
    );
}
