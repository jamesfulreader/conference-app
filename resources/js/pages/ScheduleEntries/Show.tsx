import { router } from '@inertiajs/react';
import { useState } from 'react';
import AppLayout from '../../shared/AppLayout';

interface User {
    id: number;
    name: string;
    email: string;
    role: string;
    affiliation: string | null;
}

interface Paper {
    id: number;
    title: string;
}

interface Track {
    id: number;
    name: string;
}

interface Venue {
    id: number;
    name: string;
}

interface ProgramSession {
    id: number;
    track_id: number;
    venue_id: number | null;
    title: string;
    starts_at: string;
    ends_at: string;
    track?: Track;
    venue?: Venue;
}

interface ScheduleEntry {
    id: number;
    program_session_id: number;
    paper_id: number;
    position: number;
}

interface Props {
    user: User;
    session: ProgramSession;
    entries: ScheduleEntry[];
    assigned_papers: Paper[];
    available: Paper[];
}

export default function Show({ user, session, entries, assigned_papers, available }: Props) {
    const [paperId, setPaperId] = useState('');

    function assign(e: React.FormEvent) {
        e.preventDefault();
        if (!paperId) {
            return;
        }
        router.post(`/sessions/${session.id}/entries`, { paper_id: Number(paperId) });
    }

    return (
        <AppLayout user={user} title={`Manage ${session.title}`}>
            <h2 className="text-2xl font-bold text-gray-900">{session.title}</h2>
            <p className="mt-1 text-sm text-gray-600">
                {session.track?.name} · {new Date(session.starts_at).toLocaleString()} –{' '}
                {new Date(session.ends_at).toLocaleString()} · {session.venue?.name ?? 'Venue TBA'}
            </p>

            <section className="mt-6">
                <h3 className="text-lg font-semibold text-gray-900">Scheduled papers</h3>
                <div className="mt-2 overflow-x-auto rounded border bg-white">
                    <table className="min-w-full divide-y divide-gray-200 text-sm">
                        <thead className="bg-gray-50">
                            <tr>
                                <th className="px-3 py-2 text-left font-medium text-gray-700">Position</th>
                                <th className="px-3 py-2 text-left font-medium text-gray-700">Title</th>
                                <th className="px-3 py-2"></th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-gray-100">
                            {entries.length === 0 && (
                                <tr>
                                    <td colSpan={3} className="px-3 py-4 text-center text-gray-500">
                                        No papers assigned yet.
                                    </td>
                                </tr>
                            )}
                            {entries.map((entry) => {
                                const paper = assigned_papers.find((p) => p.id === entry.paper_id);
                                return (
                                    <tr key={entry.id}>
                                        <td className="px-3 py-2 text-gray-700">{entry.position + 1}</td>
                                        <td className="px-3 py-2 text-gray-900">
                                            {paper?.title ?? `(paper ${entry.paper_id})`}
                                        </td>
                                        <td className="px-3 py-2 text-right">
                                            <button
                                                type="button"
                                                onClick={() => {
                                                    if (confirm('Remove this paper from the session?')) {
                                                        router.delete(`/sessions/${session.id}/entries/${entry.id}`);
                                                    }
                                                }}
                                                className="text-red-600 hover:text-red-800"
                                            >
                                                Remove
                                            </button>
                                        </td>
                                    </tr>
                                );
                            })}
                        </tbody>
                    </table>
                </div>
            </section>

            <section className="mt-6">
                <h3 className="text-lg font-semibold text-gray-900">Add accepted paper</h3>
                <form onSubmit={assign} className="mt-2 flex gap-2 rounded border bg-white p-3">
                    <select
                        value={paperId}
                        onChange={(e) => setPaperId(e.target.value)}
                        className="flex-1 rounded border-gray-300"
                    >
                        <option value="">Choose an accepted paper</option>
                        {available.map((p) => (
                            <option key={p.id} value={p.id}>
                                {p.title}
                            </option>
                        ))}
                    </select>
                    <button
                        type="submit"
                        disabled={!paperId}
                        className="rounded bg-blue-600 px-3 py-1.5 text-sm font-medium text-white hover:bg-blue-700 disabled:opacity-50"
                    >
                        Add
                    </button>
                </form>
            </section>
        </AppLayout>
    );
}
