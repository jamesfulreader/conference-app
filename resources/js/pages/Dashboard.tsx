import AppLayout from '../shared/AppLayout';
import { Link } from '@inertiajs/react';

interface User {
    id: number;
    name: string;
    email: string;
    role: string;
    affiliation: string | null;
}

interface Stats {
    papers: number;
    reviews_due: number;
    pending_decisions: number;
    accepted_papers: number;
    active_workshops: number;
    unread_proposals: number;
}

interface Props {
    user: User;
    stats?: Stats;
}

interface Card {
    label: string;
    value: number;
    href?: string;
}

function StatCard({ card }: { card: Card }) {
    const body = (
        <div className="rounded border bg-white p-4">
            <div className="text-sm text-gray-500">{card.label}</div>
            <div className="mt-1 text-3xl font-semibold text-gray-900">{card.value}</div>
        </div>
    );
    if (!card.href) {
        return body;
    }
    return (
        <Link href={card.href} className="block transition hover:bg-gray-50">
            {body}
        </Link>
    );
}

export default function Dashboard({ user, stats }: Props) {
    const role = user.role;
    const cards: Card[] = [];

    if (stats) {
        if (role === 'author') {
            cards.push({ label: 'My papers', value: stats.papers, href: '/papers' });
            cards.push({ label: 'Accepted papers', value: stats.accepted_papers, href: '/program' });
            cards.push({ label: 'Workshops I can enrol in', value: stats.active_workshops, href: '/workshops' });
        } else if (role === 'reviewer') {
            cards.push({ label: 'Assigned papers', value: stats.papers, href: '/reviews' });
            cards.push({ label: 'Reviews due', value: stats.reviews_due, href: '/reviews' });
            cards.push({ label: 'Workshops I can enrol in', value: stats.active_workshops, href: '/workshops' });
        } else if (role === 'editor' || role === 'chair') {
            cards.push({ label: 'Papers in the system', value: stats.papers, href: '/papers' });
            cards.push({ label: 'Awaiting decision', value: stats.pending_decisions, href: '/papers' });
            cards.push({ label: 'Accepted papers', value: stats.accepted_papers, href: '/program' });
            if (role === 'chair') {
                cards.push({ label: 'Workshop proposals', value: stats.unread_proposals, href: '/workshops' });
            }
        }
    }

    return (
        <AppLayout user={user} title="Dashboard">
            <h2 className="text-2xl font-bold text-gray-900">Welcome, {user.name}</h2>
            <p className="mt-1 text-gray-600">
                You are logged in as <strong>{user.role}</strong>.
            </p>

            {cards.length > 0 && (
                <div className="mt-6 grid grid-cols-1 gap-4 sm:grid-cols-3">
                    {cards.map((card) => (
                        <StatCard key={card.label} card={card} />
                    ))}
                </div>
            )}
        </AppLayout>
    );
}
