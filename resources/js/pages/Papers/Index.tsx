import { Link } from '@inertiajs/react';
import AppLayout from '../../shared/AppLayout';
import { statusClass, statusLabel, type Paper, type User } from '../../types';

interface Props {
    user: User;
    papers: Paper[];
}

export default function Index({ user, papers }: Props) {
    return (
        <AppLayout user={user} title="My papers">
            <div className="flex items-center justify-between">
                <h2 className="text-2xl font-bold text-gray-900">My papers</h2>
                <Link
                    href="/papers/create"
                    className="rounded bg-blue-600 px-4 py-2 text-sm font-medium text-white hover:bg-blue-700"
                >
                    Submit a paper
                </Link>
            </div>

            {papers.length === 0 ? (
                <p className="mt-6 text-gray-600">You have not submitted any papers yet.</p>
            ) : (
                <table className="mt-6 w-full border-collapse rounded bg-white shadow">
                    <thead>
                        <tr className="border-b text-left text-sm text-gray-600">
                            <th className="px-4 py-3">Title</th>
                            <th className="px-4 py-3">Track</th>
                            <th className="px-4 py-3">Status</th>
                            <th className="px-4 py-3">Submitted</th>
                        </tr>
                    </thead>
                    <tbody>
                        {papers.map((paper) => (
                            <tr key={paper.id} className="border-b last:border-0">
                                <td className="px-4 py-3">
                                    <Link
                                        href={`/papers/${paper.id}`}
                                        className="font-medium text-blue-600 hover:underline"
                                    >
                                        {paper.title}
                                    </Link>
                                </td>
                                <td className="px-4 py-3 text-gray-700">{paper.track?.name ?? '—'}</td>
                                <td className="px-4 py-3">
                                    <span
                                        className={`rounded px-2 py-1 text-xs font-medium ${statusClass(paper.status)}`}
                                    >
                                        {statusLabel(paper.status)}
                                    </span>
                                </td>
                                <td className="px-4 py-3 text-gray-700">
                                    {new Date(paper.submitted_at).toLocaleDateString()}
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            )}
        </AppLayout>
    );
}
