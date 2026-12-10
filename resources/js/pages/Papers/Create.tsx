import { useForm } from '@inertiajs/react';
import AppLayout from '../../shared/AppLayout';
import type { Track, User } from '../../types';

interface AuthorRow {
    name: string;
    email: string;
    affiliation: string;
    is_corresponding: boolean;
}

interface Props {
    user: User;
    tracks: Track[];
}

export default function Create({ user, tracks }: Props) {
    const { data, setData, post, processing, errors } = useForm({
        title: '',
        abstract: '',
        keywords: '',
        track_id: 0,
        authors: [
            {
                name: user.name,
                email: user.email,
                affiliation: user.affiliation ?? '',
                is_corresponding: true,
            },
        ] as AuthorRow[],
        pdf: null as File | null,
    });

    const fieldError = (key: string): string | undefined => (errors as Record<string, string>)[key];

    function setAuthor(index: number, patch: Partial<AuthorRow>) {
        setData(
            'authors',
            data.authors.map((a, i) => (i === index ? { ...a, ...patch } : a)),
        );
    }

    function setCorresponding(index: number) {
        setData(
            'authors',
            data.authors.map((a, i) => ({ ...a, is_corresponding: i === index })),
        );
    }

    function addAuthor() {
        setData('authors', [...data.authors, { name: '', email: '', affiliation: '', is_corresponding: false }]);
    }

    function removeAuthor(index: number) {
        const authors = data.authors.filter((_, i) => i !== index);
        if (authors.length > 0 && !authors.some((a) => a.is_corresponding)) {
            authors[0] = { ...authors[0], is_corresponding: true };
        }
        setData('authors', authors);
    }

    function handleSubmit(e: React.FormEvent) {
        e.preventDefault();
        post('/papers', { forceFormData: true });
    }

    return (
        <AppLayout user={user} title="Submit a paper">
            <h2 className="text-2xl font-bold text-gray-900">Submit a paper</h2>
            <form onSubmit={handleSubmit} className="mt-6 max-w-3xl space-y-6">
                <div>
                    <label htmlFor="title" className="block text-sm font-medium text-gray-700">
                        Title
                    </label>
                    <input
                        id="title"
                        type="text"
                        value={data.title}
                        onChange={(e) => setData('title', e.target.value)}
                        className="mt-1 block w-full rounded border-gray-300 shadow-sm"
                        autoFocus
                    />
                    {fieldError('title') && <p className="mt-1 text-sm text-red-600">{fieldError('title')}</p>}
                </div>

                <div>
                    <label htmlFor="abstract" className="block text-sm font-medium text-gray-700">
                        Abstract
                    </label>
                    <textarea
                        id="abstract"
                        value={data.abstract}
                        onChange={(e) => setData('abstract', e.target.value)}
                        rows={6}
                        className="mt-1 block w-full rounded border-gray-300 shadow-sm"
                    />
                    {fieldError('abstract') && <p className="mt-1 text-sm text-red-600">{fieldError('abstract')}</p>}
                </div>

                <div>
                    <label htmlFor="keywords" className="block text-sm font-medium text-gray-700">
                        Keywords <span className="font-normal text-gray-500">(comma-separated, optional)</span>
                    </label>
                    <input
                        id="keywords"
                        type="text"
                        value={data.keywords}
                        onChange={(e) => setData('keywords', e.target.value)}
                        className="mt-1 block w-full rounded border-gray-300 shadow-sm"
                    />
                    {fieldError('keywords') && <p className="mt-1 text-sm text-red-600">{fieldError('keywords')}</p>}
                </div>

                <div>
                    <label htmlFor="track_id" className="block text-sm font-medium text-gray-700">
                        Track
                    </label>
                    <select
                        id="track_id"
                        value={data.track_id}
                        onChange={(e) => setData('track_id', Number(e.target.value))}
                        className="mt-1 block w-full rounded border-gray-300 shadow-sm"
                    >
                        <option value={0}>Choose a track…</option>
                        {tracks.map((track) => (
                            <option key={track.id} value={track.id}>
                                {track.name}
                            </option>
                        ))}
                    </select>
                    {fieldError('track_id') && <p className="mt-1 text-sm text-red-600">{fieldError('track_id')}</p>}
                </div>

                <div>
                    <h3 className="text-sm font-medium text-gray-700">Authors</h3>
                    <p className="mt-1 text-sm text-gray-500">
                        List every author and mark exactly one as the corresponding author.
                    </p>
                    {fieldError('authors') && <p className="mt-2 text-sm text-red-600">{fieldError('authors')}</p>}

                    <div className="mt-3 space-y-4">
                        {data.authors.map((author, index) => (
                            <div key={index} className="rounded border border-gray-200 p-4">
                                <div className="flex items-start gap-3">
                                    <div className="grow space-y-3">
                                        <div>
                                            <label className="block text-xs font-medium text-gray-600">Name</label>
                                            <input
                                                type="text"
                                                value={author.name}
                                                onChange={(e) => setAuthor(index, { name: e.target.value })}
                                                className="mt-1 block w-full rounded border-gray-300 shadow-sm"
                                            />
                                            {fieldError(`authors.${index}.name`) && (
                                                <p className="mt-1 text-sm text-red-600">
                                                    {fieldError(`authors.${index}.name`)}
                                                </p>
                                            )}
                                        </div>
                                        <div>
                                            <label className="block text-xs font-medium text-gray-600">Email</label>
                                            <input
                                                type="email"
                                                value={author.email}
                                                onChange={(e) => setAuthor(index, { email: e.target.value })}
                                                className="mt-1 block w-full rounded border-gray-300 shadow-sm"
                                            />
                                            {fieldError(`authors.${index}.email`) && (
                                                <p className="mt-1 text-sm text-red-600">
                                                    {fieldError(`authors.${index}.email`)}
                                                </p>
                                            )}
                                        </div>
                                        <div>
                                            <label className="block text-xs font-medium text-gray-600">
                                                Affiliation
                                            </label>
                                            <input
                                                type="text"
                                                value={author.affiliation}
                                                onChange={(e) => setAuthor(index, { affiliation: e.target.value })}
                                                className="mt-1 block w-full rounded border-gray-300 shadow-sm"
                                            />
                                            {fieldError(`authors.${index}.affiliation`) && (
                                                <p className="mt-1 text-sm text-red-600">
                                                    {fieldError(`authors.${index}.affiliation`)}
                                                </p>
                                            )}
                                        </div>
                                    </div>
                                    <div className="flex flex-col items-end gap-2">
                                        <label className="flex items-center gap-2 text-sm text-gray-700">
                                            <input
                                                type="radio"
                                                name="corresponding"
                                                checked={author.is_corresponding}
                                                onChange={() => setCorresponding(index)}
                                            />
                                            Corresponding
                                        </label>
                                        {data.authors.length > 1 && (
                                            <button
                                                type="button"
                                                onClick={() => removeAuthor(index)}
                                                className="text-sm text-red-600 hover:underline"
                                            >
                                                Remove
                                            </button>
                                        )}
                                    </div>
                                </div>
                            </div>
                        ))}
                    </div>

                    <button
                        type="button"
                        onClick={addAuthor}
                        className="mt-3 rounded border border-gray-300 px-3 py-1.5 text-sm text-gray-700 hover:bg-gray-50"
                    >
                        Add author
                    </button>
                </div>

                <div>
                    <label htmlFor="pdf" className="block text-sm font-medium text-gray-700">
                        Paper (PDF)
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
                    Submit paper
                </button>
            </form>
        </AppLayout>
    );
}
