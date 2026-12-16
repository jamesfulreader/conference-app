import { Link } from '@inertiajs/react';
import AppLayout from '../../shared/AppLayout';
import { reviewStatusClass, reviewStatusLabel, type MyReview, type ReviewStatus, type User } from '../../types';

interface Props {
    user: User;
    reviews: MyReview[];
}

function actionLabel(status: ReviewStatus): string {
    switch (status) {
        case 'assigned':
            return 'Accept or decline';
        case 'accepted':
            return 'Write review';
        case 'submitted':
            return 'View review';
        default:
            return 'View';
    }
}

export default function Index({ user, reviews }: Props) {
    return (
        <AppLayout user={user} title="My reviews">
            <h2 className="text-2xl font-bold text-gray-900">My assigned papers</h2>
            <p className="mt-2 text-gray-600">Reviews are blind: author details are never shown here.</p>

            {reviews.length === 0 ? (
                <p className="mt-6 text-gray-600">You have no assigned papers right now.</p>
            ) : (
                <table className="mt-6 w-full border-collapse rounded bg-white shadow">
                    <thead>
                        <tr className="border-b text-left text-sm text-gray-600">
                            <th className="px-4 py-3">Paper</th>
                            <th className="px-4 py-3">Track</th>
                            <th className="px-4 py-3">Due</th>
                            <th className="px-4 py-3">Status</th>
                            <th className="px-4 py-3">Actions</th>
                        </tr>
                    </thead>
                    <tbody>
                        {reviews.map((review) => (
                            <tr key={review.id} className="border-b last:border-0">
                                <td className="px-4 py-3">
                                    <Link
                                        href={`/reviews/${review.id}`}
                                        className="font-medium text-blue-600 hover:underline"
                                    >
                                        {review.paper.title}
                                    </Link>
                                </td>
                                <td className="px-4 py-3 text-gray-700">{review.paper.track_name}</td>
                                <td className="px-4 py-3 text-gray-700">
                                    {new Date(review.due_at).toLocaleDateString()}
                                </td>
                                <td className="px-4 py-3">
                                    <span
                                        className={`rounded px-2 py-1 text-xs font-medium ${reviewStatusClass(review.status)}`}
                                    >
                                        {reviewStatusLabel(review.status)}
                                    </span>
                                </td>
                                <td className="px-4 py-3">
                                    <div className="flex flex-col gap-1 text-sm">
                                        <Link href={`/reviews/${review.id}`} className="text-blue-600 hover:underline">
                                            {actionLabel(review.status)}
                                        </Link>
                                        <a
                                            href={`/papers/${review.paper.id}/file`}
                                            className="text-blue-600 hover:underline"
                                        >
                                            Download PDF
                                        </a>
                                    </div>
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            )}
        </AppLayout>
    );
}
