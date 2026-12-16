import { Link } from '@inertiajs/react';
import AppLayout from '../../shared/AppLayout';
import { statusClass, statusLabel, type Paper, type Track, type User } from '../../types';

interface Filters {
    track_id: number;
    status: string;
}

interface ReviewLoad {
    paper_id: number;
    active: number;
}

interface Props {
    user: User;
    papers: Paper[];
    tracks: Track[];
    filters: Filters;
    review_loads: ReviewLoad[];
}

const statusOptions = [
    'submitted',
    'under_review',
    'reviewed',
    'accepted',
    'rejected',
    'returned',
    'camera_ready',
    'withdrawn',
];

export default function Index({ user, papers, tracks, filters, review_loads }: Props) {
    const isEditor = user.role === 'editor' || user.role === 'chair';
    const activeByPaper = new Map(review_loads.map((load) => [load.paper_id, load.active]));

    return (
        <AppLayout user={user} title={isEditor ? 'Papers' : 'My papers'}>
            <div className="flex items-center justify-between">
                <h2 className="text-2xl font-bold text-gray-900">{isEditor ? 'Papers' : 'My papers'}</h2>
                {!isEditor && (
                    <Link
                        href="/papers/create"
                        className="rounded bg-blue-600 px-4 py-2 text-sm font-medium text-white hover:bg-blue-700"
                    >
                        Submit a paper
                    </Link>
                )}
            </div>

            {isEditor && (
                <form
                    method="GET"
                    action="/papers"
                    className="mt-6 flex flex-wrap items-end gap-4 rounded bg-white p-4 shadow"
                >
                    <div>
                        <label htmlFor="track_id" className="block text-sm font-medium text-gray-700">
                            Track
                        </label>
                        <select
                            id="track_id"
                            name="track_id"
                            defaultValue={filters.track_id || ''}
                            className="mt-1 block w-48 rounded border-gray-300 shadow-sm"
                        >
                            <option value="">All tracks</option>
                            {tracks.map((track) => (
                                <option key={track.id} value={track.id}>
                                    {track.name}
                                </option>
                            ))}
                        </select>
                    </div>
                    <div>
                        <label htmlFor="status" className="block text-sm font-medium text-gray-700">
                            Status
                        </label>
                        <select
                            id="status"
                            name="status"
                            defaultValue={filters.status}
                            className="mt-1 block w-48 rounded border-gray-300 shadow-sm"
                        >
                            <option value="">All statuses</option>
                            {statusOptions.map((status) => (
                                <option key={status} value={status}>
                                    {statusLabel(status)}
                                </option>
                            ))}
                        </select>
                    </div>
                    <button
                        type="submit"
                        className="rounded bg-blue-600 px-4 py-2 text-sm font-medium text-white hover:bg-blue-700"
                    >
                        Filter
                    </button>
                </form>
            )}

            {papers.length === 0 ? (
                <p className="mt-6 text-gray-600">
                    {isEditor ? 'No papers match these filters.' : 'You have not submitted any papers yet.'}
                </p>
            ) : (
                <table className="mt-6 w-full border-collapse rounded bg-white shadow">
                    <thead>
                        <tr className="border-b text-left text-sm text-gray-600">
                            <th className="px-4 py-3">Title</th>
                            <th className="px-4 py-3">Track</th>
                            <th className="px-4 py-3">Status</th>
                            <th className="px-4 py-3">Submitted</th>
                            {isEditor && <th className="px-4 py-3">Actions</th>}
                        </tr>
                    </thead>
                    <tbody>
                        {papers.map((paper) => (
                            <tr key={paper.id} className="border-b last:border-0">
                                <td className="px-4 py-3">
                                    <Link
                                        href={`/papers/${paper.id}`}
                                        className="font-medium text-blue-600 hover:underline"
                                    >
                                        {paper.title}
                                    </Link>
                                </td>
                                <td className="px-4 py-3 text-gray-700">{paper.track?.name ?? '—'}</td>
                                <td className="px-4 py-3">
                                    <span
                                        className={`rounded px-2 py-1 text-xs font-medium ${statusClass(paper.status)}`}
                                    >
                                        {statusLabel(paper.status)}
                                    </span>
                                    {isEditor &&
                                        paper.status === 'under_review' &&
                                        (activeByPaper.get(paper.id) ?? 0) < 2 && (
                                            <span className="ml-1 rounded bg-red-100 px-2 py-1 text-xs font-medium text-red-800">
                                                Needs reviewer
                                            </span>
                                        )}
                                </td>
                                <td className="px-4 py-3 text-gray-700">
                                    {new Date(paper.submitted_at).toLocaleDateString()}
                                </td>
                                {isEditor && (
                                    <td className="px-4 py-3">
                                        {(paper.status === 'submitted' || paper.status === 'under_review') && (
                                            <Link
                                                href={`/papers/${paper.id}/reviews/create`}
                                                className="text-sm text-blue-600 hover:underline"
                                            >
                                                Assign reviewers
                                            </Link>
                                        )}
                                    </td>
                                )}
                            </tr>
                        ))}
                    </tbody>
                </table>
            )}
        </AppLayout>
    );
}
