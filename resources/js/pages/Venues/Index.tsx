import { router } from '@inertiajs/react';
import AppLayout from '../../shared/AppLayout';

interface User {
    id: number;
    name: string;
    email: string;
    role: string;
    affiliation: string | null;
}

interface Venue {
    id: number;
    name: string;
    capacity: number | null;
    notes: string | null;
}

interface Props {
    user: User;
    venues: Venue[];
}

export default function Index({ user, venues }: Props) {
    const canManage = user.role === 'chair' || user.role === 'editor';

    return (
        <AppLayout user={user} title="Venues">
            <div className="flex items-center justify-between">
                <h2 className="text-2xl font-bold text-gray-900">Venues</h2>
                {canManage && (
                    <a
                        href="/venues/create"
                        className="rounded bg-blue-600 px-3 py-1.5 text-sm font-medium text-white hover:bg-blue-700"
                    >
                        Add venue
                    </a>
                )}
            </div>

            <div className="mt-4 overflow-x-auto rounded border bg-white">
                <table className="min-w-full divide-y divide-gray-200 text-sm">
                    <thead className="bg-gray-50">
                        <tr>
                            <th className="px-3 py-2 text-left font-medium text-gray-700">Name</th>
                            <th className="px-3 py-2 text-right font-medium text-gray-700">Capacity</th>
                            <th className="px-3 py-2 text-left font-medium text-gray-700">Notes</th>
                            {canManage && <th className="px-3 py-2"></th>}
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-gray-100">
                        {venues.length === 0 && (
                            <tr>
                                <td colSpan={canManage ? 4 : 3} className="px-3 py-4 text-center text-gray-500">
                                    No venues yet.
                                </td>
                            </tr>
                        )}
                        {venues.map((venue) => (
                            <tr key={venue.id}>
                                <td className="px-3 py-2 text-gray-900">{venue.name}</td>
                                <td className="px-3 py-2 text-right text-gray-700">{venue.capacity ?? '—'}</td>
                                <td className="px-3 py-2 text-gray-700">{venue.notes ?? ''}</td>
                                {canManage && (
                                    <td className="px-3 py-2 text-right">
                                        <button
                                            type="button"
                                            onClick={() => {
                                                if (confirm(`Remove ${venue.name}?`)) {
                                                    router.delete(`/venues/${venue.id}`);
                                                }
                                            }}
                                            className="text-red-600 hover:text-red-800"
                                        >
                                            Remove
                                        </button>
                                    </td>
                                )}
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
        </AppLayout>
    );
}
