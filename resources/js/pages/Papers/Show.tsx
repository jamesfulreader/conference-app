import { Form, Link, usePage } from '@inertiajs/react';
import AppLayout from '../../shared/AppLayout';
import {
    statusClass,
    statusLabel,
    decisionLabels,
    type Paper,
    type Review,
    type StatusEvent,
    type User,
} from '../../types';

interface Props {
    user: User;
    paper: Paper;
    history: StatusEvent[];
    reviews?: Review[];
}

const activeStatuses = ['submitted', 'under_review', 'reviewed', 'returned', 'accepted'];

function authorName(actor: StatusEvent['actor']): string {
    return actor?.name ?? 'system';
}

export default function Show({ user, paper, history, reviews }: Props) {
    const status = usePage().props.status;
    const canWithdraw = activeStatuses.includes(paper.status);
    const isOwner = paper.id > 0; // owner check is enforced server-side; this is just for UI hints
    const isEditor = user.role === 'editor' || user.role === 'chair';
    const showDecisionButton = isEditor && paper.status === 'reviewed' && (reviews ?? []).length > 0;
    const showResubmitButton = paper.status === 'returned';
    const showCameraReadyButton = paper.status === 'accepted';

    return (
        <AppLayout user={user} title={paper.title}>
            {typeof status === 'string' && (
                <div className="mb-6 rounded border border-green-200 bg-green-50 px-4 py-3 text-sm text-green-800">
                    {status}
                </div>
            )}

            <div className="flex items-start justify-between gap-4">
                <h2 className="text-2xl font-bold text-gray-900">{paper.title}</h2>
                <span className={`rounded px-2 py-1 text-xs font-medium ${statusClass(paper.status)}`}>
                    {statusLabel(paper.status)}
                </span>
            </div>

            <dl className="mt-6 grid grid-cols-1 gap-6 rounded bg-white p-6 shadow sm:grid-cols-2">
                <div>
                    <dt className="text-sm font-medium text-gray-500">Track</dt>
                    <dd className="mt-1 text-gray-900">{paper.track?.name ?? '—'}</dd>
                </div>
                <div>
                    <dt className="text-sm font-medium text-gray-500">Submitted</dt>
                    <dd className="mt-1 text-gray-900">{new Date(paper.submitted_at).toLocaleString()}</dd>
                </div>
                <div>
                    <dt className="text-sm font-medium text-gray-500">Keywords</dt>
                    <dd className="mt-1 text-gray-900">{paper.keywords || '—'}</dd>
                </div>
                <div>
                    <dt className="text-sm font-medium text-gray-500">Paper file</dt>
                    <dd className="mt-1">
                        <a href={`/papers/${paper.id}/file`} className="text-blue-600 hover:underline">
                            Download PDF
                        </a>
                    </dd>
                </div>
                {paper.camera_ready_path && (
                    <div>
                        <dt className="text-sm font-medium text-gray-500">Camera-ready</dt>
                        <dd className="mt-1 text-green-700">Uploaded</dd>
                    </div>
                )}
                {paper.decision_note && (
                    <div className="sm:col-span-2">
                        <dt className="text-sm font-medium text-gray-500">Editor note</dt>
                        <dd className="mt-1 whitespace-pre-wrap text-gray-900">{paper.decision_note}</dd>
                    </div>
                )}
                <div className="sm:col-span-2">
                    <dt className="text-sm font-medium text-gray-500">Abstract</dt>
                    <dd className="mt-1 whitespace-pre-wrap text-gray-900">{paper.abstract}</dd>
                </div>
                <div className="sm:col-span-2">
                    <dt className="text-sm font-medium text-gray-500">Authors</dt>
                    <dd className="mt-1 text-gray-900">
                        <ul className="space-y-1">
                            {(paper.authors ?? []).map((author) => (
                                <li key={author.id}>
                                    {author.name} <span className="text-gray-500">({author.email})</span>
                                    {author.affiliation ? (
                                        <span className="text-gray-500"> — {author.affiliation}</span>
                                    ) : null}
                                    {author.is_corresponding ? (
                                        <span className="ml-2 rounded bg-gray-100 px-2 py-0.5 text-xs text-gray-700">
                                            corresponding
                                        </span>
                                    ) : null}
                                </li>
                            ))}
                        </ul>
                    </dd>
                </div>
            </dl>

            {isEditor && (reviews ?? []).length > 0 && (
                <section className="mt-8 rounded bg-white p-6 shadow">
                    <h3 className="text-lg font-semibold text-gray-900">Reviews</h3>
                    <ul className="mt-4 space-y-4">
                        {(reviews ?? []).map((review) => (
                            <li key={review.id} className="rounded border border-gray-200 p-4 text-sm">
                                <div className="flex flex-wrap items-center justify-between gap-2">
                                    <span className="font-medium text-gray-700">
                                        Recommendation: {review.recommendation ?? '—'}
                                    </span>
                                    <span className="text-xs text-gray-500">
                                        Due {new Date(review.due_at).toLocaleDateString()}
                                    </span>
                                </div>
                                <dl className="mt-2 grid grid-cols-2 gap-2 text-xs text-gray-600 sm:grid-cols-4">
                                    <div>Originality: {review.originality_score ?? '—'}</div>
                                    <div>Technical: {review.technical_quality_score ?? '—'}</div>
                                    <div>Relevance: {review.relevance_score ?? '—'}</div>
                                    <div>Presentation: {review.presentation_score ?? '—'}</div>
                                </dl>
                                {review.comments_to_author && (
                                    <div className="mt-3">
                                        <dt className="text-xs font-medium text-gray-500">Comments to author</dt>
                                        <dd className="mt-1 whitespace-pre-wrap text-gray-800">
                                            {review.comments_to_author}
                                        </dd>
                                    </div>
                                )}
                                {review.confidential_comments_to_editor && (
                                    <div className="mt-3">
                                        <dt className="text-xs font-medium text-gray-500">
                                            Confidential comments to editor
                                        </dt>
                                        <dd className="mt-1 whitespace-pre-wrap text-gray-800">
                                            {review.confidential_comments_to_editor}
                                        </dd>
                                    </div>
                                )}
                            </li>
                        ))}
                    </ul>
                </section>
            )}

            <section className="mt-8 rounded bg-white p-6 shadow">
                <h3 className="text-lg font-semibold text-gray-900">Status history</h3>
                {(history ?? []).length === 0 ? (
                    <p className="mt-3 text-sm text-gray-500">No transitions recorded yet.</p>
                ) : (
                    <ol className="mt-4 space-y-3">
                        {(history ?? []).map((event) => (
                            <li key={event.id} className="rounded border border-gray-200 p-3 text-sm">
                                <div className="flex flex-wrap items-center justify-between gap-2">
                                    <span className="font-medium text-gray-800">
                                        {event.from_status
                                            ? `${statusLabel(event.from_status)} → ${statusLabel(event.to_status)}`
                                            : `Created as ${statusLabel(event.to_status)}`}
                                    </span>
                                    <span className="text-xs text-gray-500">
                                        {new Date(event.created_at).toLocaleString()} · {authorName(event.actor)}
                                    </span>
                                </div>
                                {event.note && <p className="mt-1 whitespace-pre-wrap text-gray-700">{event.note}</p>}
                            </li>
                        ))}
                    </ol>
                )}
            </section>

            <div className="mt-6 flex flex-wrap items-center gap-3">
                <Link href="/papers" className="text-sm text-blue-600 hover:underline">
                    Back to {isEditor ? 'papers' : 'my papers'}
                </Link>
                {showDecisionButton && (
                    <Link
                        href={`/papers/${paper.id}/decision/create`}
                        className="rounded bg-purple-600 px-4 py-2 text-sm font-medium text-white hover:bg-purple-700"
                    >
                        Record decision
                    </Link>
                )}
                {showResubmitButton && (
                    <Link
                        href={`/papers/${paper.id}/resubmissions/create`}
                        className="rounded bg-blue-600 px-4 py-2 text-sm font-medium text-white hover:bg-blue-700"
                    >
                        Upload revised PDF
                    </Link>
                )}
                {showCameraReadyButton && (
                    <Link
                        href={`/papers/${paper.id}/camera-ready/create`}
                        className="rounded bg-green-600 px-4 py-2 text-sm font-medium text-white hover:bg-green-700"
                    >
                        Upload camera-ready
                    </Link>
                )}
                {canWithdraw && (
                    <Form action={`/papers/${paper.id}`} method="delete">
                        <button
                            type="submit"
                            className="rounded border border-red-300 px-4 py-2 text-sm font-medium text-red-700 hover:bg-red-50"
                        >
                            Withdraw paper
                        </button>
                    </Form>
                )}
            </div>
        </AppLayout>
    );
}
