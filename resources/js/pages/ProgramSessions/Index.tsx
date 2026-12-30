import { router } from '@inertiajs/react';
import AppLayout from '../../shared/AppLayout';

interface User {
    id: number;
    name: string;
    email: string;
    role: string;
    affiliation: string | null;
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

interface Props {
    user: User;
    sessions: ProgramSession[];
    venues: Venue[];
}

export default function Index({ user, sessions, venues }: Props) {
    const canManage = user.role === 'chair' || user.role === 'editor';

    return (
        <AppLayout user={user} title="Programme">
            <div className="flex items-center justify-between">
                <h2 className="text-2xl font-bold text-gray-900">Programme</h2>
                {canManage && (
                    <a
                        href="/sessions/create"
                        className="rounded bg-blue-600 px-3 py-1.5 text-sm font-medium text-white hover:bg-blue-700"
                    >
                        Add session
                    </a>
                )}
            </div>

            <div className="mt-4 overflow-x-auto rounded border bg-white">
                <table className="min-w-full divide-y divide-gray-200 text-sm">
                    <thead className="bg-gray-50">
                        <tr>
                            <th className="px-3 py-2 text-left font-medium text-gray-700">Starts</th>
                            <th className="px-3 py-2 text-left font-medium text-gray-700">Ends</th>
                            <th className="px-3 py-2 text-left font-medium text-gray-700">Title</th>
                            <th className="px-3 py-2 text-left font-medium text-gray-700">Track</th>
                            <th className="px-3 py-2 text-left font-medium text-gray-700">Venue</th>
                            <th className="px-3 py-2"></th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-gray-100">
                        {sessions.length === 0 && (
                            <tr>
                                <td colSpan={6} className="px-3 py-4 text-center text-gray-500">
                                    No sessions yet.
                                </td>
                            </tr>
                        )}
                        {sessions.map((session) => (
                            <tr key={session.id}>
                                <td className="px-3 py-2 text-gray-700">
                                    {new Date(session.starts_at).toLocaleString()}
                                </td>
                                <td className="px-3 py-2 text-gray-700">
                                    {new Date(session.ends_at).toLocaleString()}
                                </td>
                                <td className="px-3 py-2 text-gray-900">{session.title}</td>
                                <td className="px-3 py-2 text-gray-700">{session.track?.name ?? ''}</td>
                                <td className="px-3 py-2 text-gray-700">{session.venue?.name ?? '—'}</td>
                                <td className="px-3 py-2 text-right">
                                    <a
                                        href={`/sessions/${session.id}/entries`}
                                        className="text-blue-600 hover:text-blue-800"
                                    >
                                        Manage papers
                                    </a>
                                    {canManage && (
                                        <button
                                            type="button"
                                            onClick={() => {
                                                if (confirm(`Remove ${session.title}?`)) {
                                                    router.delete(`/sessions/${session.id}`);
                                                }
                                            }}
                                            className="ml-3 text-red-600 hover:text-red-800"
                                        >
                                            Remove
                                        </button>
                                    )}
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>

            {venues.length === 0 && canManage && (
                <p className="mt-4 rounded border bg-yellow-50 p-3 text-sm text-yellow-800">
                    Add a venue before creating sessions.
                </p>
            )}
        </AppLayout>
    );
}
