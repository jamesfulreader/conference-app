import { useForm } from '@inertiajs/react';
import AppLayout from '../../shared/AppLayout';
import { decisionLabels, type Paper, type User } from '../../types';

interface ReviewBrief {
    recommendation: string | null;
    comments_to_author: string | null;
}

interface AuthorBrief {
    name: string;
    email: string;
    is_corresponding: boolean;
    affiliation: string | null;
}

interface Props {
    user: User;
    paper: Paper;
    authors: AuthorBrief[];
    reviews: ReviewBrief[];
}

export default function Create({ user, paper, reviews }: Props) {
    const { data, setData, post, processing, errors } = useForm({
        decision: '',
        note: '',
    });

    const fieldError = (key: string): string | undefined => (errors as Record<string, string>)[key];

    function handleSubmit(e: React.FormEvent) {
        e.preventDefault();
        post(`/papers/${paper.id}/decision`);
    }

    return (
        <AppLayout user={user} title={`Decision: ${paper.title}`}>
            <h2 className="text-2xl font-bold text-gray-900">Record a decision</h2>
            <p className="mt-1 text-sm text-gray-600">
                The corresponding author will be emailed with your note and the reviewer comments.
            </p>

            <section className="mt-6 rounded bg-white p-6 shadow">
                <h3 className="text-lg font-semibold text-gray-900">Submitted reviews</h3>
                {reviews.length === 0 ? (
                    <p className="mt-3 text-sm text-gray-500">No submitted reviews yet.</p>
                ) : (
                    <ol className="mt-4 space-y-4 text-sm">
                        {reviews.map((review, i) => (
                            <li key={i} className="rounded border border-gray-200 p-4">
                                <div className="font-medium text-gray-700">
                                    Review {i + 1}: recommendation {review.recommendation ?? '—'}
                                </div>
                                {review.comments_to_author ? (
                                    <p className="mt-2 whitespace-pre-wrap text-gray-800">
                                        {review.comments_to_author}
                                    </p>
                                ) : (
                                    <p className="mt-2 text-gray-500">No comments to author.</p>
                                )}
                            </li>
                        ))}
                    </ol>
                )}
            </section>

            <form onSubmit={handleSubmit} className="mt-6 max-w-2xl space-y-6 rounded bg-white p-6 shadow">
                <div>
                    <label className="block text-sm font-medium text-gray-700">Decision</label>
                    <div className="mt-2 space-y-2">
                        {(['accept', 'reject', 'revise'] as const).map((value) => (
                            <label key={value} className="flex items-center gap-2 text-sm text-gray-700">
                                <input
                                    type="radio"
                                    name="decision"
                                    value={value}
                                    checked={data.decision === value}
                                    onChange={() => setData('decision', value)}
                                />
                                {decisionLabels[value]}
                            </label>
                        ))}
                    </div>
                    {fieldError('decision') && <p className="mt-1 text-sm text-red-600">{fieldError('decision')}</p>}
                </div>

                <div>
                    <label htmlFor="note" className="block text-sm font-medium text-gray-700">
                        Note to author (optional)
                    </label>
                    <textarea
                        id="note"
                        value={data.note}
                        onChange={(e) => setData('note', e.target.value)}
                        rows={6}
                        className="mt-1 block w-full rounded border-gray-300 shadow-sm"
                    />
                    {fieldError('note') && <p className="mt-1 text-sm text-red-600">{fieldError('note')}</p>}
                </div>

                <button
                    type="submit"
                    disabled={processing}
                    className="rounded bg-purple-600 px-4 py-2 text-sm font-medium text-white hover:bg-purple-700 disabled:opacity-50"
                >
                    Record decision
                </button>
            </form>
        </AppLayout>
    );
}
