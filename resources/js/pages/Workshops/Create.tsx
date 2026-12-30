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
        title: '',
        description: '',
        capacity: 20,
    });

    function submit(e: React.FormEvent) {
        e.preventDefault();
        form.post('/workshops');
    }

    return (
        <AppLayout user={user} title="Propose workshop">
            <h2 className="text-2xl font-bold text-gray-900">Propose workshop</h2>

            <form onSubmit={submit} className="mt-6 max-w-xl space-y-4 rounded border bg-white p-6">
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

                <div>
                    <label className="block text-sm font-medium text-gray-700">Description</label>
                    <textarea
                        value={form.data.description}
                        onChange={(e) => form.setData('description', e.target.value)}
                        rows={4}
                        className="mt-1 w-full rounded border-gray-300"
                    />
                </div>

                <div>
                    <label className="block text-sm font-medium text-gray-700">Capacity</label>
                    <input
                        type="number"
                        value={form.data.capacity}
                        onChange={(e) => form.setData('capacity', Number(e.target.value))}
                        className="mt-1 w-full rounded border-gray-300"
                    />
                    {form.errors.capacity && <div className="text-sm text-red-600">{form.errors.capacity}</div>}
                </div>

                <div className="flex justify-end gap-2">
                    <a href="/workshops" className="rounded border px-3 py-1.5 text-sm text-gray-700 hover:bg-gray-50">
                        Cancel
                    </a>
                    <button
                        type="submit"
                        disabled={form.processing}
                        className="rounded bg-blue-600 px-3 py-1.5 text-sm font-medium text-white hover:bg-blue-700 disabled:opacity-50"
                    >
                        Submit proposal
                    </button>
                </div>
            </form>
        </AppLayout>
    );
}
