import { Head } from '@inertiajs/react';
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
    const navLinks: { label: string; href: string; roles: string[] }[] = [
        { label: 'Dashboard', href: '/dashboard', roles: ['author', 'reviewer', 'editor', 'chair'] },
        { label: 'My Papers', href: '/papers', roles: ['author'] },
        { label: 'Reviews', href: '/reviews', roles: ['reviewer'] },
        { label: 'Papers', href: '/papers/editor', roles: ['editor', 'chair'] },
        { label: 'Tracks', href: '/tracks', roles: ['chair'] },
        { label: 'Users', href: '/users', roles: ['chair'] },
        { label: 'Settings', href: '/settings', roles: ['chair'] },
    ];

    const visibleLinks = navLinks.filter((link) => link.roles.includes(user.role));

    return (
        <>
            <Head title={title ?? 'CCIS'} />
            <div className="min-h-screen bg-gray-100">
                <nav className="border-b bg-white">
                    <div className="mx-auto flex max-w-5xl items-center justify-between px-4 py-3">
                        <div className="flex items-center gap-6">
                            <a href="/dashboard" className="font-semibold text-gray-900">
                                CCIS
                            </a>
                            <div className="flex gap-1">
                                {visibleLinks.map((link) => (
                                    <a
                                        key={link.href}
                                        href={link.href}
                                        className="rounded px-3 py-1 text-sm text-gray-600 hover:bg-gray-100 hover:text-gray-900"
                                    >
                                        {link.label}
                                    </a>
                                ))}
                            </div>
                        </div>
                        <div className="flex items-center gap-4 text-sm">
                            <span className="text-gray-500">
                                {user.name} ({user.role})
                            </span>
                            <form method="POST" action="/logout">
                                <button
                                    type="submit"
                                    className="text-gray-500 hover:text-gray-700"
                                >
                                    Log out
                                </button>
                            </form>
                        </div>
                    </div>
                </nav>
                <main className="mx-auto max-w-5xl px-4 py-8">{children}</main>
            </div>
        </>
    );
}
