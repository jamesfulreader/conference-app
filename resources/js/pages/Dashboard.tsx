import AppLayout from '../shared/AppLayout';

interface User {
    id: number;
    name: string;
    email: string;
    role: string;
    affiliation: string | null;
}

interface Props {
    user: User;
}

export default function Dashboard({ user }: Props) {
    return (
        <AppLayout user={user} title="Dashboard">
            <h2 className="text-2xl font-bold text-gray-900">Welcome, {user.name}</h2>
            <p className="mt-2 text-gray-600">
                You are logged in as <strong>{user.role}</strong>.
            </p>
        </AppLayout>
    );
}
