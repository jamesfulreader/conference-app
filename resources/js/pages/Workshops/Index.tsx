import { router } from '@inertiajs/react';
import AppLayout from '../../shared/AppLayout';

interface User {
    id: number;
    name: string;
    email: string;
    role: string;
    affiliation: string | null;
}

interface Workshop {
    id: number;
    title: string;
    description: string | null;
    capacity: number;
    status: string;
    proposer?: { name: string };
}

interface Props {
    user: User;
    workshops: Workshop[];
    counts: Record<string, number>;
    enrolled_ids: Record<string, boolean>;
}

const statusLabels: Record<string, string> = {
    proposed: 'Proposed',
    accepted: 'Accepted',
    rejected: 'Rejected',
};

const statusClasses: Record<string, string> = {
    proposed: 'bg-yellow-100 text-yellow-800',
    accepted: 'bg-green-100 text-green-800',
    rejected: 'bg-red-100 text-red-800',
};

export default function Index({ user, workshops, counts, enrolled_ids }: Props) {
    const canDecide = user.role === 'chair';

    return (
        <AppLayout user={user} title="Workshops">
            <div className="flex items-center justify-between">
                <h2 className="text-2xl font-bold text-gray-900">Workshops</h2>
                <a
                    href="/workshops/create"
                    className="rounded bg-blue-600 px-3 py-1.5 text-sm font-medium text-white hover:bg-blue-700"
                >
                    Propose workshop
                </a>
            </div>

            <div className="mt-4 space-y-3">
                {workshops.length === 0 && (
                    <p className="rounded border bg-white p-4 text-gray-500">No workshops yet.</p>
                )}
                {workshops.map((ws) => {
                    const count = counts[ws.id] ?? 0;
                    const full = count >= ws.capacity;
                    const enrolled = !!enrolled_ids[ws.id];
                    const openForEnrolment = ws.status === 'accepted' && !full;
                    return (
                        <article key={ws.id} className="rounded border bg-white p-4">
                            <div className="flex items-start justify-between gap-3">
                                <div>
                                    <h3 className="text-lg font-semibold text-gray-900">{ws.title}</h3>
                                    {ws.proposer && (
                                        <p className="text-xs text-gray-500">Proposed by {ws.proposer.name}</p>
                                    )}
                                    {ws.description && <p className="mt-2 text-sm text-gray-700">{ws.description}</p>}
                                    <p className="mt-2 text-sm text-gray-600">
                                        {count} / {ws.capacity} enrolled
                                    </p>
                                </div>
                                <span
                                    className={`inline-block rounded px-2 py-0.5 text-xs font-medium ${
                                        statusClasses[ws.status] ?? 'bg-gray-100 text-gray-800'
                                    }`}
                                >
                                    {statusLabels[ws.status] ?? ws.status}
                                </span>
                            </div>

                            <div className="mt-3 flex flex-wrap gap-2">
                                {openForEnrolment && !enrolled && (
                                    <button
                                        type="button"
                                        onClick={() => router.post(`/workshops/${ws.id}/enroll`)}
                                        className="rounded bg-blue-600 px-3 py-1 text-sm text-white hover:bg-blue-700"
                                    >
                                        Enrol me
                                    </button>
                                )}
                                {enrolled && (
                                    <button
                                        type="button"
                                        onClick={() => {
                                            if (confirm('Withdraw from this workshop?')) {
                                                router.delete(`/workshops/${ws.id}/enroll`);
                                            }
                                        }}
                                        className="rounded border border-gray-300 px-3 py-1 text-sm text-gray-700 hover:bg-gray-50"
                                    >
                                        Withdraw
                                    </button>
                                )}
                                {full && ws.status === 'accepted' && (
                                    <span className="rounded bg-red-50 px-2 py-1 text-xs text-red-700">Full</span>
                                )}
                                {canDecide && ws.status === 'proposed' && (
                                    <>
                                        <button
                                            type="button"
                                            onClick={() =>
                                                router.post(`/workshops/${ws.id}/decide`, { decision: 'accept' })
                                            }
                                            className="rounded bg-green-600 px-3 py-1 text-sm text-white hover:bg-green-700"
                                        >
                                            Accept
                                        </button>
                                        <button
                                            type="button"
                                            onClick={() =>
                                                router.post(`/workshops/${ws.id}/decide`, { decision: 'reject' })
                                            }
                                            className="rounded bg-red-600 px-3 py-1 text-sm text-white hover:bg-red-700"
                                        >
                                            Reject
                                        </button>
                                    </>
                                )}
                            </div>
                        </article>
                    );
                })}
            </div>
        </AppLayout>
    );
}
