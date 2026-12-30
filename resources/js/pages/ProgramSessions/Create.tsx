import { useForm } from '@inertiajs/react';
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

interface Props {
    user: User;
    tracks: Track[];
    venues: Venue[];
}

export default function Create({ user, tracks, venues }: Props) {
    const form = useForm({
        track_id: '',
        venue_id: '',
        title: '',
        starts_at: '',
        ends_at: '',
    });

    function submit(e: React.FormEvent) {
        e.preventDefault();
        form.post('/sessions');
    }

    return (
        <AppLayout user={user} title="Add session">
            <h2 className="text-2xl font-bold text-gray-900">Add session</h2>

            <form onSubmit={submit} className="mt-6 max-w-xl space-y-4 rounded border bg-white p-6">
                <div>
                    <label className="block text-sm font-medium text-gray-700">Track</label>
                    <select
                        value={form.data.track_id}
                        onChange={(e) => form.setData('track_id', e.target.value)}
                        className="mt-1 w-full rounded border-gray-300"
                    >
                        <option value="">Choose a track</option>
                        {tracks.map((t) => (
                            <option key={t.id} value={t.id}>
                                {t.name}
                            </option>
                        ))}
                    </select>
                    {form.errors.track_id && <div className="text-sm text-red-600">{form.errors.track_id}</div>}
                </div>

                <div>
                    <label className="block text-sm font-medium text-gray-700">Venue</label>
                    <select
                        value={form.data.venue_id}
                        onChange={(e) => form.setData('venue_id', e.target.value)}
                        className="mt-1 w-full rounded border-gray-300"
                    >
                        <option value="">No venue yet</option>
                        {venues.map((v) => (
                            <option key={v.id} value={v.id}>
                                {v.name}
                            </option>
                        ))}
                    </select>
                </div>

                <div>
                    <label className="block text-sm font-medium text-gray-700">Title</label>
                    <input
                        type="text"
                        value={form.data.title}
                        onChange={(e) => form.setData('title', e.target.value)}
                        className="mt-1 w-full rounded border-gray-300"
                    />
                    {form.errors.title && <div className="text-sm text-red-600">{form.errors.title}</div>}
                </div>

                <div className="grid grid-cols-2 gap-4">
                    <div>
                        <label className="block text-sm font-medium text-gray-700">Starts at</label>
                        <input
                            type="datetime-local"
                            value={form.data.starts_at}
                            onChange={(e) => form.setData('starts_at', e.target.value)}
                            className="mt-1 w-full rounded border-gray-300"
                        />
                        {form.errors.starts_at && <div className="text-sm text-red-600">{form.errors.starts_at}</div>}
                    </div>
                    <div>
                        <label className="block text-sm font-medium text-gray-700">Ends at</label>
                        <input
                            type="datetime-local"
                            value={form.data.ends_at}
                            onChange={(e) => form.setData('ends_at', e.target.value)}
                            className="mt-1 w-full rounded border-gray-300"
                        />
                        {form.errors.ends_at && <div className="text-sm text-red-600">{form.errors.ends_at}</div>}
                    </div>
                </div>

                <div className="flex justify-end gap-2">
                    <a href="/sessions" className="rounded border px-3 py-1.5 text-sm text-gray-700 hover:bg-gray-50">
                        Cancel
                    </a>
                    <button
                        type="submit"
                        disabled={form.processing}
                        className="rounded bg-blue-600 px-3 py-1.5 text-sm font-medium text-white hover:bg-blue-700 disabled:opacity-50"
                    >
                        Add session
                    </button>
                </div>
            </form>
        </AppLayout>
    );
}
