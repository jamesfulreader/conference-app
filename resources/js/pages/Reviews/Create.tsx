import { useForm } from '@inertiajs/react';
import AppLayout from '../../shared/AppLayout';
import { statusClass, statusLabel, type Paper, type User } from '../../types';

interface Candidate {
    id: number;
    name: string;
    email: string;
    tracks: string[];
    active_reviews: number;
    conflicted: boolean;
    track_match: boolean;
}

interface Assignment {
    reviewer_name: string;
    status: string;
    due_at: string;
}

interface Props {
    user: User;
    paper: Paper;
    reviewers: Candidate[];
    assignments: Assignment[];
    open_slots: number;
}

export default function Create({ user, paper, reviewers, assignments, open_slots }: Props) {
    const { data, setData, post, processing, errors } = useForm({
        reviewer_ids: [] as number[],
    });

    const fieldError = (key: string): string | undefined => (errors as Record<string, string>)[key];
    const needsReplacement = assignments.some((assignment) => assignment.status === 'declined');

    function toggle(id: number) {
        if (data.reviewer_ids.includes(id)) {
            setData(
                'reviewer_ids',
                data.reviewer_ids.filter((x) => x !== id),
            );
        } else if (data.reviewer_ids.length < open_slots) {
            setData('reviewer_ids', [...data.reviewer_ids, id]);
        }
    }

    function handleSubmit(e: React.FormEvent) {
        e.preventDefault();
        post(`/papers/${paper.id}/reviews`);
    }

    return (
        <AppLayout user={user} title={`Assign reviewers — ${paper.title}`}>
            <h2 className="text-2xl font-bold text-gray-900">Assign reviewers</h2>
            <p className="mt-2 text-gray-700">
                {paper.title}{' '}
                <span className={`rounded px-2 py-1 text-xs font-medium ${statusClass(paper.status)}`}>
                    {statusLabel(paper.status)}
                </span>
            </p>

            {assignments.length > 0 && (
                <div className="mt-6">
                    <h3 className="text-lg font-medium text-gray-900">Current assignments</h3>
                    <table className="mt-3 w-full border-collapse rounded bg-white shadow">
                        <thead>
                            <tr className="border-b text-left text-sm text-gray-600">
                                <th className="px-4 py-3">Reviewer</th>
                                <th className="px-4 py-3">Status</th>
                                <th className="px-4 py-3">Due</th>
                            </tr>
                        </thead>
                        <tbody>
                            {assignments.map((assignment) => (
                                <tr key={assignment.reviewer_name} className="border-b last:border-0">
                                    <td className="px-4 py-3 text-gray-900">{assignment.reviewer_name}</td>
                                    <td className="px-4 py-3 text-gray-700">{assignment.status}</td>
                                    <td className="px-4 py-3 text-gray-700">
                                        {new Date(assignment.due_at).toLocaleDateString()}
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            )}

            <form onSubmit={handleSubmit} className="mt-6 space-y-6">
                <div>
                    <h3 className="text-lg font-medium text-gray-900">Reviewers</h3>
                    <p className="mt-1 text-sm text-gray-600">
                        {open_slots <= 0
                            ? 'This paper already has its two reviewers.'
                            : `Select exactly ${open_slots} ${open_slots === 1 ? 'reviewer' : 'reviewers'} to fill the open ${open_slots === 1 ? 'slot' : 'slots'}. Reviewers with a matching track are listed first.`}
                    </p>
                    {needsReplacement && (
                        <p className="mt-1 text-sm text-amber-700">
                            A reviewer declined this assignment — a replacement is needed.
                        </p>
                    )}
                    {fieldError('reviewer_ids') && (
                        <p className="mt-1 text-sm text-red-600">{fieldError('reviewer_ids')}</p>
                    )}
                    {fieldError('paper') && <p className="mt-1 text-sm text-red-600">{fieldError('paper')}</p>}
                    <table className="mt-3 w-full border-collapse rounded bg-white shadow">
                        <thead>
                            <tr className="border-b text-left text-sm text-gray-600">
                                <th className="px-4 py-3">Select</th>
                                <th className="px-4 py-3">Name</th>
                                <th className="px-4 py-3">Tracks</th>
                                <th className="px-4 py-3">Active reviews</th>
                                <th className="px-4 py-3">Notes</th>
                            </tr>
                        </thead>
                        <tbody>
                            {reviewers.map((reviewer) => {
                                const selected = data.reviewer_ids.includes(reviewer.id);
                                const disabled =
                                    reviewer.conflicted || (!selected && data.reviewer_ids.length >= open_slots);

                                return (
                                    <tr key={reviewer.id} className="border-b last:border-0">
                                        <td className="px-4 py-3">
                                            <input
                                                type="checkbox"
                                                checked={selected}
                                                disabled={disabled}
                                                onChange={() => toggle(reviewer.id)}
                                                aria-label={`Select ${reviewer.name}`}
                                            />
                                        </td>
                                        <td className="px-4 py-3">
                                            <div className="font-medium text-gray-900">{reviewer.name}</div>
                                            <div className="text-sm text-gray-500">{reviewer.email}</div>
                                        </td>
                                        <td className="px-4 py-3 text-gray-700">
                                            {reviewer.tracks.length > 0 ? reviewer.tracks.join(', ') : '—'}
                                        </td>
                                        <td className="px-4 py-3 text-gray-700">{reviewer.active_reviews} / 4</td>
                                        <td className="px-4 py-3 text-sm">
                                            {reviewer.conflicted && (
                                                <span className="rounded bg-red-100 px-2 py-1 text-xs font-medium text-red-800">
                                                    Conflict of interest
                                                </span>
                                            )}
                                            {reviewer.track_match && (
                                                <span className="ml-1 rounded bg-green-100 px-2 py-1 text-xs font-medium text-green-800">
                                                    Track match
                                                </span>
                                            )}
                                        </td>
                                    </tr>
                                );
                            })}
                        </tbody>
                    </table>
                </div>

                <button
                    type="submit"
                    disabled={processing || open_slots <= 0 || data.reviewer_ids.length !== open_slots}
                    className="rounded bg-blue-600 px-4 py-2 text-sm font-medium text-white hover:bg-blue-700 disabled:opacity-50"
                >
                    Assign reviewers
                </button>
            </form>
        </AppLayout>
    );
}
