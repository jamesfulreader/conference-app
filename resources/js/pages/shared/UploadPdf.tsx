import { useForm } from '@inertiajs/react';
import AppLayout from '../../shared/AppLayout';
import type { Paper, User } from '../../types';

interface Props {
    user: User;
    paper: Paper;
    submitUrl: string;
    title: string;
    description: string;
    buttonLabel: string;
}

export default function UploadPdf({ user, paper, submitUrl, title, description, buttonLabel }: Props) {
    const { data, setData, post, processing, errors } = useForm({
        pdf: null as File | null,
    });

    const fieldError = (key: string): string | undefined => (errors as Record<string, string>)[key];

    function handleSubmit(e: React.FormEvent) {
        e.preventDefault();
        post(submitUrl, { forceFormData: true });
    }

    return (
        <AppLayout user={user} title={title}>
            <h2 className="text-2xl font-bold text-gray-900">{title}</h2>
            <p className="mt-1 text-sm text-gray-600">{description}</p>
            <p className="mt-1 text-sm text-gray-600">
                Paper: <span className="font-medium text-gray-900">{paper.title}</span>
            </p>

            <form onSubmit={handleSubmit} className="mt-6 max-w-xl space-y-6 rounded bg-white p-6 shadow">
                <div>
                    <label htmlFor="pdf" className="block text-sm font-medium text-gray-700">
                        PDF
                    </label>
                    <input
                        id="pdf"
                        type="file"
                        accept=".pdf,application/pdf"
                        onChange={(e) => setData('pdf', e.target.files?.[0] ?? null)}
                        className="mt-1 block w-full text-sm text-gray-700"
                    />
                    {fieldError('pdf') && <p className="mt-1 text-sm text-red-600">{fieldError('pdf')}</p>}
                </div>

                <button
                    type="submit"
                    disabled={processing}
                    className="rounded bg-blue-600 px-4 py-2 text-sm font-medium text-white hover:bg-blue-700 disabled:opacity-50"
                >
                    {buttonLabel}
                </button>
            </form>
        </AppLayout>
    );
}
