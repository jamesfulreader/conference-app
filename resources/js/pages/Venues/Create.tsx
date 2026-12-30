import { useForm } from '@inertiajs/react';
import AppLayout from '../../shared/AppLayout';

interface User {
    id: number;
    name: string;
    email: string;
    role: string;
    affiliation: string | null;
}

interface Props {
    user: User;
}

export default function Create({ user }: Props) {
    const form = useForm({
        name: '',
        capacity: '',
        notes: '',
    });

    function submit(e: React.FormEvent) {
        e.preventDefault();
        form.post('/venues');
    }

    return (
        <AppLayout user={user} title="Add venue">
            <h2 className="text-2xl font-bold text-gray-900">Add venue</h2>

            <form onSubmit={submit} className="mt-6 max-w-xl space-y-4 rounded border bg-white p-6">
                <div>
                    <label className="block text-sm font-medium text-gray-700">Name</label>
                    <input
                        type="text"
                        value={form.data.name}
                        onChange={(e) => form.setData('name', e.target.value)}
                        className="mt-1 w-full rounded border-gray-300"
                    />
                    {form.errors.name && <div className="text-sm text-red-600">{form.errors.name}</div>}
                </div>

                <div>
                    <label className="block text-sm font-medium text-gray-700">Capacity</label>
                    <input
                        type="number"
                        value={form.data.capacity}
                        onChange={(e) => form.setData('capacity', e.target.value)}
                        className="mt-1 w-full rounded border-gray-300"
                    />
                    {form.errors.capacity && <div className="text-sm text-red-600">{form.errors.capacity}</div>}
                </div>

                <div>
                    <label className="block text-sm font-medium text-gray-700">Notes</label>
                    <textarea
                        value={form.data.notes}
                        onChange={(e) => form.setData('notes', e.target.value)}
                        rows={3}
                        className="mt-1 w-full rounded border-gray-300"
                    />
                </div>

                <div className="flex justify-end gap-2">
                    <a href="/venues" className="rounded border px-3 py-1.5 text-sm text-gray-700 hover:bg-gray-50">
                        Cancel
                    </a>
                    <button
                        type="submit"
                        disabled={form.processing}
                        className="rounded bg-blue-600 px-3 py-1.5 text-sm font-medium text-white hover:bg-blue-700 disabled:opacity-50"
                    >
                        Add venue
                    </button>
                </div>
            </form>
        </AppLayout>
    );
}
