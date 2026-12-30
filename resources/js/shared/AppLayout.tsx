import { Link, usePage } from '@inertiajs/react';
import { type ReactNode } from 'react';

interface User {
    id: number;
    name: string;
    email: string;
    role: string;
    affiliation: string | null;
}

interface Props {
    user: User;
    children: ReactNode;
    title?: string;
}

export default function AppLayout({ user, children, title }: Props) {
    const status = usePage().props.status;
    const navLinks: { label: string; href: string; roles: string[] }[] = [
        { label: 'Dashboard', href: '/dashboard', roles: ['author', 'reviewer', 'editor', 'chair'] },
        { label: 'My Papers', href: '/papers', roles: ['author'] },
        { label: 'Reviews', href: '/reviews', roles: ['reviewer'] },
        { label: 'My Tracks', href: '/preferences', roles: ['reviewer'] },
        { label: 'Papers', href: '/papers', roles: ['editor', 'chair'] },
        { label: 'Reports', href: '/reports', roles: ['editor', 'chair'] },
        { label: 'Venues', href: '/venues', roles: ['editor', 'chair'] },
        { label: 'Sessions', href: '/sessions', roles: ['editor', 'chair'] },
        { label: 'Programme', href: '/program', roles: ['author', 'reviewer', 'editor', 'chair'] },
        { label: 'Workshops', href: '/workshops', roles: ['author', 'reviewer', 'editor', 'chair'] },
        // Chair admin nav (Tracks / Users / Settings) lands in M8 once those
        // CRUD pages exist. Re-add the entries below when they do.
    ];

    const visibleLinks = navLinks.filter((link) => link.roles.includes(user.role));

    return (
        <>
            <div className="min-h-screen bg-gray-100">
                <nav className="border-b bg-white">
                    <div className="mx-auto flex max-w-5xl items-center justify-between px-4 py-3">
                        <div className="flex items-center gap-6">
                            <Link href="/dashboard" className="font-semibold text-gray-900">
                                CCIS
                            </Link>
                            <div className="flex gap-1">
                                {visibleLinks.map((link) => (
                                    <Link
                                        key={link.href}
                                        href={link.href}
                                        className="rounded px-3 py-1 text-sm text-gray-600 hover:bg-gray-100 hover:text-gray-900"
                                    >
                                        {link.label}
                                    </Link>
                                ))}
                            </div>
                        </div>
                        <div className="flex items-center gap-4 text-sm">
                            <span className="text-gray-500">
                                {user.name} ({user.role})
                            </span>
                            <form method="POST" action="/logout">
                                <button type="submit" className="text-gray-500 hover:text-gray-700">
                                    Log out
                                </button>
                            </form>
                        </div>
                    </div>
                </nav>
                <main className="mx-auto max-w-5xl px-4 py-8">
                    {typeof status === 'string' && status !== '' && (
                        <div
                            role="status"
                            className="mb-6 rounded border border-green-200 bg-green-50 px-4 py-3 text-sm text-green-800"
                        >
                            {status}
                        </div>
                    )}
                    {title && (
                        <h1 className="sr-only">
                            <span>{title}</span>
                        </h1>
                    )}
                    {children}
                </main>
            </div>
        </>
    );
}
