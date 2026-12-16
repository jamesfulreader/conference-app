import { useForm } from '@inertiajs/react';
import AppLayout from '../../shared/AppLayout';
import { reviewStatusClass, reviewStatusLabel, type PaperBrief, type Review, type User } from '../../types';

interface Props {
    user: User;
    review: Review;
    paper: PaperBrief;
}

const scoreOptions = [1, 2, 3, 4, 5];

function score(value: number | null): string {
    return value === null ? '—' : `${value} / 5`;
}

export default function Show({ user, review, paper }: Props) {
    const acceptForm = useForm({ status: 'accepted' });
    const declineForm = useForm({ status: 'declined', decline_reason: '' });
    const reviewForm = useForm({
        originality_score: review.originality_score ?? 0,
        technical_quality_score: review.technical_quality_score ?? 0,
        relevance_score: review.relevance_score ?? 0,
        presentation_score: review.presentation_score ?? 0,
        recommendation: review.recommendation ?? '',
        comments_to_author: review.comments_to_author ?? '',
        confidential_comments_to_editor: review.confidential_comments_to_editor ?? '',
    });

    const pastDue = new Date() > new Date(review.due_at);
    const canRespond = review.status === 'assigned' || review.status === 'accepted';
    const canWriteReview = (review.status === 'accepted' || review.status === 'submitted') && !pastDue;
    const declineError = (declineForm.errors as Record<string, string>)['decline_reason'];
    const respondError = (declineForm.errors as Record<string, string>)['review'];
    const reviewErrors = reviewForm.errors as Record<string, string>;

    function respond(e: React.FormEvent, accept: boolean) {
        e.preventDefault();
        const form = accept ? acceptForm : declineForm;
        form.post(`/reviews/${review.id}/response`);
    }

    function submitReview(e: React.FormEvent) {
        e.preventDefault();
        reviewForm.patch(`/reviews/${review.id}`);
    }

    return (
        <AppLayout user={user} title={`Review — ${paper.title}`}>
            <h2 className="text-2xl font-bold text-gray-900">{paper.title}</h2>
            <p className="mt-2 text-gray-700">
                {paper.track_name}{' '}
                <span className={`rounded px-2 py-1 text-xs font-medium ${reviewStatusClass(review.status)}`}>
                    {reviewStatusLabel(review.status)}
                </span>
            </p>
            <p className="mt-1 text-sm text-gray-600">
                Due {new Date(review.due_at).toLocaleDateString()} ·{' '}
                <a href={`/papers/${paper.id}/file`} className="text-blue-600 hover:underline">
                    Download PDF
                </a>
            </p>

            <section className="mt-6 rounded bg-white p-6 shadow">
                <h3 className="text-lg font-medium text-gray-900">Abstract</h3>
                <p className="mt-2 whitespace-pre-line text-gray-700">{paper.abstract}</p>
                {paper.keywords && (
                    <p className="mt-3 text-sm text-gray-600">
                        <span className="font-medium">Keywords:</span> {paper.keywords}
                    </p>
                )}
            </section>

            {canRespond && (
                <section className="mt-6 rounded bg-white p-6 shadow">
                    <h3 className="text-lg font-medium text-gray-900">Assignment</h3>
                    {respondError && <p className="mt-2 text-sm text-red-600">{respondError}</p>}

                    {review.status === 'assigned' && (
                        <form onSubmit={(e) => respond(e, true)} className="mt-4">
                            <p className="text-sm text-gray-600">Do you accept this review assignment?</p>
                            <button
                                type="submit"
                                disabled={acceptForm.processing}
                                className="mt-3 rounded bg-blue-600 px-4 py-2 text-sm font-medium text-white hover:bg-blue-700 disabled:opacity-50"
                            >
                                Accept assignment
                            </button>
                        </form>
                    )}

                    <form onSubmit={(e) => respond(e, false)} className="mt-4">
                        <label htmlFor="decline_reason" className="block text-sm font-medium text-gray-700">
                            Decline reason (for example a conflict of interest)
                        </label>
                        <textarea
                            id="decline_reason"
                            value={declineForm.data.decline_reason}
                            onChange={(e) => declineForm.setData('decline_reason', e.target.value)}
                            rows={3}
                            className="mt-1 block w-full rounded border-gray-300 shadow-sm"
                        />
                        {declineError && <p className="mt-1 text-sm text-red-600">{declineError}</p>}
                        <button
                            type="submit"
                            disabled={declineForm.processing}
                            className="mt-3 rounded bg-red-600 px-4 py-2 text-sm font-medium text-white hover:bg-red-700 disabled:opacity-50"
                        >
                            Decline assignment
                        </button>
                    </form>
                </section>
            )}

            {canWriteReview ? (
                <form onSubmit={submitReview} className="mt-6 space-y-6 rounded bg-white p-6 shadow">
                    <h3 className="text-lg font-medium text-gray-900">
                        {review.status === 'submitted' ? 'Update your review' : 'Your review'}
                    </h3>
                    <p className="text-sm text-gray-600">You can update your review until the due date.</p>
                    {reviewErrors['review'] && <p className="text-sm text-red-600">{reviewErrors['review']}</p>}

                    <div className="grid grid-cols-2 gap-4">
                        {(
                            [
                                ['originality_score', 'Originality'],
                                ['technical_quality_score', 'Technical quality'],
                                ['relevance_score', 'Relevance'],
                                ['presentation_score', 'Presentation'],
                            ] as const
                        ).map(([key, label]) => (
                            <div key={key}>
                                <label htmlFor={key} className="block text-sm font-medium text-gray-700">
                                    {label} (1–5)
                                </label>
                                <select
                                    id={key}
                                    value={reviewForm.data[key] || ''}
                                    onChange={(e) => reviewForm.setData(key, Number(e.target.value))}
                                    className="mt-1 block w-full rounded border-gray-300 shadow-sm"
                                >
                                    <option value="">Choose…</option>
                                    {scoreOptions.map((option) => (
                                        <option key={option} value={option}>
                                            {option}
                                        </option>
                                    ))}
                                </select>
                                {reviewErrors[key] && <p className="mt-1 text-sm text-red-600">{reviewErrors[key]}</p>}
                            </div>
                        ))}
                    </div>

                    <div>
                        <label htmlFor="recommendation" className="block text-sm font-medium text-gray-700">
                            Recommendation
                        </label>
                        <select
                            id="recommendation"
                            value={reviewForm.data.recommendation}
                            onChange={(e) => reviewForm.setData('recommendation', e.target.value)}
                            className="mt-1 block w-full rounded border-gray-300 shadow-sm"
                        >
                            <option value="">Choose…</option>
                            <option value="accept">Accept</option>
                            <option value="revise">Revise</option>
                            <option value="reject">Reject</option>
                        </select>
                        {reviewErrors['recommendation'] && (
                            <p className="mt-1 text-sm text-red-600">{reviewErrors['recommendation']}</p>
                        )}
                    </div>

                    <div>
                        <label htmlFor="comments_to_author" className="block text-sm font-medium text-gray-700">
                            Comments to the author
                        </label>
                        <textarea
                            id="comments_to_author"
                            value={reviewForm.data.comments_to_author}
                            onChange={(e) => reviewForm.setData('comments_to_author', e.target.value)}
                            rows={5}
                            className="mt-1 block w-full rounded border-gray-300 shadow-sm"
                        />
                        {reviewErrors['comments_to_author'] && (
                            <p className="mt-1 text-sm text-red-600">{reviewErrors['comments_to_author']}</p>
                        )}
                    </div>

                    <div>
                        <label
                            htmlFor="confidential_comments_to_editor"
                            className="block text-sm font-medium text-gray-700"
                        >
                            Confidential comments to the editor
                        </label>
                        <textarea
                            id="confidential_comments_to_editor"
                            value={reviewForm.data.confidential_comments_to_editor}
                            onChange={(e) => reviewForm.setData('confidential_comments_to_editor', e.target.value)}
                            rows={5}
                            className="mt-1 block w-full rounded border-gray-300 shadow-sm"
                        />
                        {reviewErrors['confidential_comments_to_editor'] && (
                            <p className="mt-1 text-sm text-red-600">
                                {reviewErrors['confidential_comments_to_editor']}
                            </p>
                        )}
                    </div>

                    <button
                        type="submit"
                        disabled={reviewForm.processing}
                        className="rounded bg-blue-600 px-4 py-2 text-sm font-medium text-white hover:bg-blue-700 disabled:opacity-50"
                    >
                        {review.status === 'submitted' ? 'Update review' : 'Submit review'}
                    </button>
                </form>
            ) : (
                <section className="mt-6 rounded bg-white p-6 shadow">
                    <h3 className="text-lg font-medium text-gray-900">Your review</h3>
                    {review.status === 'assigned' && (
                        <p className="mt-2 text-sm text-gray-600">Accept the assignment above to write your review.</p>
                    )}
                    {pastDue && review.status !== 'submitted' && review.status !== 'declined' && (
                        <p className="mt-2 text-sm text-amber-700">The review deadline has passed.</p>
                    )}
                    <dl className="mt-4 grid grid-cols-2 gap-4 text-sm">
                        <div>
                            <dt className="font-medium text-gray-700">Originality</dt>
                            <dd className="text-gray-900">{score(review.originality_score)}</dd>
                        </div>
                        <div>
                            <dt className="font-medium text-gray-700">Technical quality</dt>
                            <dd className="text-gray-900">{score(review.technical_quality_score)}</dd>
                        </div>
                        <div>
                            <dt className="font-medium text-gray-700">Relevance</dt>
                            <dd className="text-gray-900">{score(review.relevance_score)}</dd>
                        </div>
                        <div>
                            <dt className="font-medium text-gray-700">Presentation</dt>
                            <dd className="text-gray-900">{score(review.presentation_score)}</dd>
                        </div>
                        <div>
                            <dt className="font-medium text-gray-700">Recommendation</dt>
                            <dd className="text-gray-900">{review.recommendation ?? '—'}</dd>
                        </div>
                    </dl>
                    {review.comments_to_author && (
                        <div className="mt-4">
                            <h4 className="text-sm font-medium text-gray-700">Comments to the author</h4>
                            <p className="mt-1 whitespace-pre-line text-gray-900">{review.comments_to_author}</p>
                        </div>
                    )}
                    {review.confidential_comments_to_editor && (
                        <div className="mt-4">
                            <h4 className="text-sm font-medium text-gray-700">Confidential comments to the editor</h4>
                            <p className="mt-1 whitespace-pre-line text-gray-900">
                                {review.confidential_comments_to_editor}
                            </p>
                        </div>
                    )}
                    {review.decline_reason && (
                        <div className="mt-4">
                            <h4 className="text-sm font-medium text-gray-700">Decline reason</h4>
                            <p className="mt-1 whitespace-pre-line text-gray-900">{review.decline_reason}</p>
                        </div>
                    )}
                </section>
            )}
        </AppLayout>
    );
}
