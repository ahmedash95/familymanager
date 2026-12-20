import { cva, type VariantProps } from 'class-variance-authority';
import type { HTMLAttributes } from 'react';
import { cn } from './utils';

const badgeVariants = cva(
    'inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-xs font-medium whitespace-nowrap',
    {
        variants: {
            variant: {
                default: 'bg-slate-900 text-white',
                secondary: 'bg-slate-100 text-slate-700',
                outline: 'border border-slate-200 bg-white text-slate-700',
                success: 'bg-emerald-50 text-emerald-700 ring-1 ring-inset ring-emerald-200',
                warning: 'bg-amber-50 text-amber-800 ring-1 ring-inset ring-amber-200',
                destructive: 'bg-red-50 text-red-700 ring-1 ring-inset ring-red-200',
                info: 'bg-blue-50 text-blue-700 ring-1 ring-inset ring-blue-200',
            },
        },
        defaultVariants: {
            variant: 'secondary',
        },
    },
);

export interface BadgeProps extends HTMLAttributes<HTMLSpanElement>, VariantProps<typeof badgeVariants> {}

export function Badge({ className, variant, ...props }: BadgeProps) {
    return <span className={cn(badgeVariants({ variant }), className)} {...props} />;
}
