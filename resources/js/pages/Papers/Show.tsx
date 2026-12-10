import { Form, Link, usePage } from '@inertiajs/react';
import AppLayout from '../../shared/AppLayout';
import { statusClass, statusLabel, type Paper, type User } from '../../types';

interface Props {
    user: User;
    paper: Paper;
}

const activeStatuses = ['submitted', 'under_review', 'reviewed', 'returned', 'accepted'];

export default function Show({ user, paper }: Props) {
    const status = usePage().props.status;
    const canWithdraw = activeStatuses.includes(paper.status);

    return (
        <AppLayout user={user} title={paper.title}>
            {typeof status === 'string' && (
                <div className="mb-6 rounded border border-green-200 bg-green-50 px-4 py-3 text-sm text-green-800">
                    {status}
                </div>
            )}

            <div className="flex items-start justify-between gap-4">
                <h2 className="text-2xl font-bold text-gray-900">{paper.title}</h2>
                <span className={`rounded px-2 py-1 text-xs font-medium ${statusClass(paper.status)}`}>
                    {statusLabel(paper.status)}
                </span>
            </div>

            <dl className="mt-6 grid grid-cols-1 gap-6 rounded bg-white p-6 shadow sm:grid-cols-2">
                <div>
                    <dt className="text-sm font-medium text-gray-500">Track</dt>
                    <dd className="mt-1 text-gray-900">{paper.track?.name ?? '—'}</dd>
                </div>
                <div>
                    <dt className="text-sm font-medium text-gray-500">Submitted</dt>
                    <dd className="mt-1 text-gray-900">{new Date(paper.submitted_at).toLocaleString()}</dd>
                </div>
                <div>
                    <dt className="text-sm font-medium text-gray-500">Keywords</dt>
                    <dd className="mt-1 text-gray-900">{paper.keywords || '—'}</dd>
                </div>
                <div>
                    <dt className="text-sm font-medium text-gray-500">Paper file</dt>
                    <dd className="mt-1">
                        <a href={`/papers/${paper.id}/file`} className="text-blue-600 hover:underline">
                            Download PDF
                        </a>
                    </dd>
                </div>
                <div className="sm:col-span-2">
                    <dt className="text-sm font-medium text-gray-500">Abstract</dt>
                    <dd className="mt-1 whitespace-pre-wrap text-gray-900">{paper.abstract}</dd>
                </div>
                <div className="sm:col-span-2">
                    <dt className="text-sm font-medium text-gray-500">Authors</dt>
                    <dd className="mt-1 text-gray-900">
                        <ul className="space-y-1">
                            {(paper.authors ?? []).map((author) => (
                                <li key={author.id}>
                                    {author.name} <span className="text-gray-500">({author.email})</span>
                                    {author.affiliation ? (
                                        <span className="text-gray-500"> — {author.affiliation}</span>
                                    ) : null}
                                    {author.is_corresponding ? (
                                        <span className="ml-2 rounded bg-gray-100 px-2 py-0.5 text-xs text-gray-700">
                                            corresponding
                                        </span>
                                    ) : null}
                                </li>
                            ))}
                        </ul>
                    </dd>
                </div>
            </dl>

            <div className="mt-6 flex items-center gap-4">
                <Link href="/papers" className="text-sm text-blue-600 hover:underline">
                    Back to my papers
                </Link>
                {canWithdraw && (
                    <Form action={`/papers/${paper.id}`} method="delete">
                        <button
                            type="submit"
                            className="rounded border border-red-300 px-4 py-2 text-sm font-medium text-red-700 hover:bg-red-50"
                        >
                            Withdraw paper
                        </button>
                    </Form>
                )}
            </div>
        </AppLayout>
    );
}
