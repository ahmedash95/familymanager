import { Car, FolderArchive, Home, PawPrint, User } from 'lucide-react';
import type { Profile } from '@/types';

export function ProfileAvatar({ profile, size = 'md' }: { profile: Pick<Profile, 'name' | 'type' | 'color'>; size?: 'sm' | 'md' | 'lg' }) {
    const bg = profile.color || '#334155';
    const sizeCls =
        size === 'sm' ? 'h-6 w-6 text-xs' : size === 'lg' ? 'h-11 w-11 text-base' : 'h-8 w-8 text-xs';
    const iconCls = size === 'sm' ? 'h-3.5 w-3.5' : size === 'lg' ? 'h-5 w-5' : 'h-4 w-4';

    return (
        <span
            className={`inline-flex shrink-0 items-center justify-center rounded-lg font-semibold text-white ${sizeCls}`}
            style={{ backgroundColor: bg }}
        >
            {profile.type === 'property' ? (
                <Home className={iconCls} />
            ) : profile.type === 'vehicle' ? (
                <Car className={iconCls} />
            ) : profile.type === 'pet' ? (
                <PawPrint className={iconCls} />
            ) : profile.type === 'other' ? (
                <FolderArchive className={iconCls} />
            ) : (
                profile.name.slice(0, 1).toUpperCase() || <User className={iconCls} />
            )}
        </span>
    );
}
