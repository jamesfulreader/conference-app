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
    decision_note: string | null;
    camera_ready_path: string | null;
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

export type ReviewStatus = 'assigned' | 'accepted' | 'declined' | 'submitted';

export const reviewStatusLabels: Record<string, string> = {
    assigned: 'Assigned',
    accepted: 'Accepted',
    declined: 'Declined',
    submitted: 'Submitted',
};

export const reviewStatusClasses: Record<string, string> = {
    assigned: 'bg-yellow-100 text-yellow-800',
    accepted: 'bg-blue-100 text-blue-800',
    declined: 'bg-red-100 text-red-800',
    submitted: 'bg-green-100 text-green-800',
};

export function reviewStatusLabel(status: string): string {
    return reviewStatusLabels[status] ?? status;
}

export function reviewStatusClass(status: string): string {
    return reviewStatusClasses[status] ?? 'bg-gray-100 text-gray-800';
}

export interface PaperBrief {
    id: number;
    title: string;
    abstract: string;
    keywords: string | null;
    track_name: string;
}

export interface MyReview {
    id: number;
    status: ReviewStatus;
    due_at: string;
    submitted_at: string | null;
    paper: PaperBrief;
}

export interface Review {
    id: number;
    status: ReviewStatus;
    due_at: string;
    submitted_at: string | null;
    originality_score: number | null;
    technical_quality_score: number | null;
    relevance_score: number | null;
    presentation_score: number | null;
    recommendation: string | null;
    comments_to_author: string | null;
    confidential_comments_to_editor: string | null;
    decline_reason: string | null;
}

export interface StatusEvent {
    id: number;
    from_status: string | null;
    to_status: string;
    note: string | null;
    created_at: string;
    actor: { id: number; name: string } | null;
}

export const decisionLabels: Record<string, string> = {
    accept: 'Accept',
    reject: 'Reject',
    revise: 'Return for revision',
};
