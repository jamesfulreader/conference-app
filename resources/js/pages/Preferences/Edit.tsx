import { useForm } from '@inertiajs/react';
import AppLayout from '../../shared/AppLayout';
import type { Track, User } from '../../types';

interface Props {
    user: User;
    tracks: Track[];
    track_ids: number[];
}

export default function Edit({ user, tracks, track_ids }: Props) {
    const { data, setData, put, processing, errors } = useForm({
        track_ids: track_ids,
    });

    const trackErrors = Object.entries(errors as Record<string, string>).filter(([key]) => key.startsWith('track_ids'));

    function toggle(id: number) {
        if (data.track_ids.includes(id)) {
            setData(
                'track_ids',
                data.track_ids.filter((x) => x !== id),
            );
        } else if (data.track_ids.length < 3) {
            setData('track_ids', [...data.track_ids, id]);
        }
    }

    function handleSubmit(e: React.FormEvent) {
        e.preventDefault();
        put('/preferences');
    }

    return (
        <AppLayout user={user} title="My tracks">
            <h2 className="text-2xl font-bold text-gray-900">My preferred tracks</h2>
            <p className="mt-2 text-gray-600">
                Choose between one and three tracks you would like to review for. Editors use this when they assign
                papers.
            </p>

            <form onSubmit={handleSubmit} className="mt-6 max-w-xl space-y-6 rounded bg-white p-6 shadow">
                {trackErrors.map(([key, message]) => (
                    <p key={key} className="text-sm text-red-600">
                        {message}
                    </p>
                ))}

                <div className="space-y-3">
                    {tracks.map((track) => (
                        <label key={track.id} className="flex items-start gap-3">
                            <input
                                type="checkbox"
                                checked={data.track_ids.includes(track.id)}
                                disabled={!data.track_ids.includes(track.id) && data.track_ids.length >= 3}
                                onChange={() => toggle(track.id)}
                                className="mt-1"
                            />
                            <span>
                                <span className="block font-medium text-gray-900">{track.name}</span>
                                {track.description && (
                                    <span className="block text-sm text-gray-600">{track.description}</span>
                                )}
                            </span>
                        </label>
                    ))}
                </div>

                <p className="text-sm text-gray-600">{data.track_ids.length} of 3 selected</p>

                <button
                    type="submit"
                    disabled={processing || data.track_ids.length < 1}
                    className="rounded bg-blue-600 px-4 py-2 text-sm font-medium text-white hover:bg-blue-700 disabled:opacity-50"
                >
                    Save tracks
                </button>
            </form>
        </AppLayout>
    );
}
