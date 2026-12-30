import AppLayout from '../../shared/AppLayout';
import { statusLabels, type User } from '../../types';

interface Summary {
    total_papers: number;
    decided_papers: number;
    accept_rate: number;
}

interface TrackCount {
    track_id: number;
    track_name: string;
    total: number;
    accepted: number;
    rejected: number;
    under_review: number;
    pending: number;
}

interface StatusCount {
    status: string;
    count: number;
}

interface ReviewerLoad {
    reviewer_id: number;
    reviewer_name: string;
    active: number;
    submitted: number;
    total: number;
}

interface Props {
    user: User;
    summary: Summary;
    by_track: TrackCount[];
    by_status: StatusCount[];
    workload: ReviewerLoad[];
}

export default function Show({ user, summary, by_track, by_status, workload }: Props) {
    const ratePct = summary.decided_papers > 0 ? `${Math.round(summary.accept_rate * 100)}%` : '—';

    return (
        <AppLayout user={user} title="Reports">
            <h2 className="text-2xl font-bold text-gray-900">Reports</h2>

            <section className="mt-6 grid grid-cols-1 gap-4 sm:grid-cols-3">
                <div className="rounded border bg-white p-4">
                    <div className="text-sm text-gray-500">Total papers</div>
                    <div className="mt-1 text-3xl font-semibold">{summary.total_papers}</div>
                </div>
                <div className="rounded border bg-white p-4">
                    <div className="text-sm text-gray-500">Decided papers</div>
                    <div className="mt-1 text-3xl font-semibold">{summary.decided_papers}</div>
                </div>
                <div className="rounded border bg-white p-4">
                    <div className="text-sm text-gray-500">Acceptance rate</div>
                    <div className="mt-1 text-3xl font-semibold">{ratePct}</div>
                </div>
            </section>

            <section className="mt-8">
                <h3 className="text-lg font-semibold text-gray-900">Papers by track</h3>
                <div className="mt-2 overflow-x-auto rounded border bg-white">
                    <table className="min-w-full divide-y divide-gray-200 text-sm">
                        <thead className="bg-gray-50">
                            <tr>
                                <th className="px-3 py-2 text-left font-medium text-gray-700">Track</th>
                                <th className="px-3 py-2 text-right font-medium text-gray-700">Total</th>
                                <th className="px-3 py-2 text-right font-medium text-gray-700">Submitted</th>
                                <th className="px-3 py-2 text-right font-medium text-gray-700">Under review</th>
                                <th className="px-3 py-2 text-right font-medium text-gray-700">Accepted</th>
                                <th className="px-3 py-2 text-right font-medium text-gray-700">Rejected</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-gray-100">
                            {by_track.map((row) => (
                                <tr key={row.track_id}>
                                    <td className="px-3 py-2 text-gray-900">{row.track_name}</td>
                                    <td className="px-3 py-2 text-right text-gray-700">{row.total}</td>
                                    <td className="px-3 py-2 text-right text-gray-700">{row.pending}</td>
                                    <td className="px-3 py-2 text-right text-gray-700">{row.under_review}</td>
                                    <td className="px-3 py-2 text-right text-gray-700">{row.accepted}</td>
                                    <td className="px-3 py-2 text-right text-gray-700">{row.rejected}</td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            </section>

            <section className="mt-8">
                <h3 className="text-lg font-semibold text-gray-900">Papers by status</h3>
                <div className="mt-2 overflow-x-auto rounded border bg-white">
                    <table className="min-w-full divide-y divide-gray-200 text-sm">
                        <thead className="bg-gray-50">
                            <tr>
                                <th className="px-3 py-2 text-left font-medium text-gray-700">Status</th>
                                <th className="px-3 py-2 text-right font-medium text-gray-700">Count</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-gray-100">
                            {by_status.map((row) => (
                                <tr key={row.status}>
                                    <td className="px-3 py-2 text-gray-900">
                                        {statusLabels[row.status] ?? row.status}
                                    </td>
                                    <td className="px-3 py-2 text-right text-gray-700">{row.count}</td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            </section>

            <section className="mt-8">
                <h3 className="text-lg font-semibold text-gray-900">Reviewer workload</h3>
                <div className="mt-2 overflow-x-auto rounded border bg-white">
                    <table className="min-w-full divide-y divide-gray-200 text-sm">
                        <thead className="bg-gray-50">
                            <tr>
                                <th className="px-3 py-2 text-left font-medium text-gray-700">Reviewer</th>
                                <th className="px-3 py-2 text-right font-medium text-gray-700">Active</th>
                                <th className="px-3 py-2 text-right font-medium text-gray-700">Submitted</th>
                                <th className="px-3 py-2 text-right font-medium text-gray-700">Total ever</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-gray-100">
                            {workload.map((row) => (
                                <tr key={row.reviewer_id}>
                                    <td className="px-3 py-2 text-gray-900">{row.reviewer_name}</td>
                                    <td className="px-3 py-2 text-right text-gray-700">{row.active}</td>
                                    <td className="px-3 py-2 text-right text-gray-700">{row.submitted}</td>
                                    <td className="px-3 py-2 text-right text-gray-700">{row.total}</td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            </section>
        </AppLayout>
    );
}
