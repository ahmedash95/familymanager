export interface User {
    id: number;
    name: string;
    email: string;
}

export interface Profile {
    id: number;
    name: string;
    slug: string;
    type: 'person' | 'property' | 'vehicle' | 'pet' | 'other';
    color: string | null;
    notes: string | null;
    entity_count?: number;
}

export interface Category {
    id: number;
    parent_id: number | null;
    name: string;
    slug: string;
    profile_types: string | null;
    sort_order: number;
    entity_count?: number;
}

export interface Tag {
    id: number;
    name: string;
    slug: string;
    color: string | null;
    entity_count?: number;
}

export interface DocumentVersion {
    id: number;
    document_entity_id: number;
    label: string | null;
    status: 'current' | 'expired' | 'superseded' | 'archived';
    is_companion: boolean;
    original_filename: string;
    storage_path: string;
    mime_type: string;
    file_size: number;
    issued_on: string | null;
    expires_on: string | null;
    notes: string | null;
    ocr_status: 'pending' | 'completed' | 'skipped' | 'failed';
    ocr_text: string | null;
    invoice_vendor: string | null;
    invoice_number: string | null;
    invoice_date: string | null;
    invoice_due_date: string | null;
    invoice_amount: string | null;
    invoice_currency: string | null;
    invoice_status: 'unpaid' | 'paid' | 'reimbursed' | null;
    created_at: string;
    updated_at: string;
    entity?: DocumentEntity | null;
    tags?: Tag[];
}

export interface DocumentEntity {
    id: number;
    primary_profile_id: number;
    category_id: number | null;
    title: string;
    slug: string;
    description: string | null;
    is_pinned: boolean;
    created_at: string;
    updated_at: string;
    primary_profile?: Profile | null;
    secondary_profiles?: Profile[];
    category?: Category | null;
    tags?: Tag[];
    versions?: DocumentVersion[];
}

export type ScanSource = 'flatbed' | 'feeder';
export type ScanColorMode = 'color' | 'grayscale';

export interface PrinterSettings {
    id: number;
    url: string;
    source: ScanSource;
    color_mode: ScanColorMode;
    resolution: number;
}

export interface PrinterCheck {
    ok: boolean;
    code?: string;
    message?: string;
    model?: string;
    settings?: PrinterSettings;
}

export interface ScanProblem {
    code: string;
    message: string;
}

export interface ScanSuggestions {
    title?: string;
    description?: string;
    profile_id?: number;
    category_id?: number;
    tag_ids?: number[];
    label?: string;
    issued_on?: string;
    expires_on?: string;
    invoice_vendor?: string;
    invoice_number?: string;
    invoice_date?: string;
    invoice_due_date?: string;
    invoice_amount?: string;
    invoice_currency?: string;
}

export interface Scan {
    id: number;
    status: 'connecting' | 'scanning' | 'review' | 'reading' | 'suggesting' | 'ready' | 'saving';
    source: ScanSource;
    progress: string | null;
    notice: string | null;
    pages: { id: number; position: number; updated_at: string }[];
    error: ScanProblem | null;
    suggestions: ScanSuggestions | null;
}

export interface SharedPageProps {
    [key: string]: unknown;
    name: string;
    status?: string | null;
    auth: {
        user: User | null;
    };
    sidebarProfiles?: Profile[];
    sidebarTags?: Tag[];
}

export function formatBytes(bytes: number): string {
    if (bytes < 1024) return `${bytes} B`;
    if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
    return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}
