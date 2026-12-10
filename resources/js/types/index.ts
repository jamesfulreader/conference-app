export interface User {
    id: number;
    name: string;
    email: string;
    role: string;
    affiliation: string | null;
}

export interface Track {
    id: number;
    name: string;
    description: string | null;
}

export interface PaperAuthor {
    id: number;
    name: string;
    email: string;
    affiliation: string | null;
    is_corresponding: boolean;
    position: number;
}

export interface Paper {
    id: number;
    title: string;
    abstract: string;
    keywords: string | null;
    status: string;
    submitted_at: string;
    track?: Track;
    authors?: PaperAuthor[];
}

export const statusLabels: Record<string, string> = {
    submitted: 'Submitted',
    under_review: 'Under review',
    reviewed: 'Reviewed',
    accepted: 'Accepted',
    rejected: 'Rejected',
    returned: 'Returned for revision',
    camera_ready: 'Camera ready',
    withdrawn: 'Withdrawn',
};

export const statusClasses: Record<string, string> = {
    submitted: 'bg-blue-100 text-blue-800',
    under_review: 'bg-yellow-100 text-yellow-800',
    reviewed: 'bg-purple-100 text-purple-800',
    accepted: 'bg-green-100 text-green-800',
    rejected: 'bg-red-100 text-red-800',
    returned: 'bg-orange-100 text-orange-800',
    camera_ready: 'bg-green-100 text-green-800',
    withdrawn: 'bg-gray-200 text-gray-700',
};

export function statusLabel(status: string): string {
    return statusLabels[status] ?? status;
}

export function statusClass(status: string): string {
    return statusClasses[status] ?? 'bg-gray-100 text-gray-800';
}
