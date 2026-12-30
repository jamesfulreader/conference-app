import { Head, Link } from '@inertiajs/react';

interface Props {
    laravelVersion: string;
    name: string;
}

export default function Welcome({ name }: Props) {
    return (
        <>
            <Head title={name} />

            <div className="min-h-screen bg-gray-100">
                <nav className="border-b bg-white">
                    <div className="mx-auto flex max-w-5xl items-center justify-between px-4 py-3">
                        <span className="font-semibold text-gray-900">{name}</span>
                        <div className="flex items-center gap-2 text-sm">
                            <Link href="/login" className="rounded px-3 py-1 text-gray-700 hover:bg-gray-100">
                                Log in
                            </Link>
                            <Link
                                href="/register"
                                className="rounded bg-blue-600 px-3 py-1 text-white hover:bg-blue-700"
                            >
                                Register
                            </Link>
                        </div>
                    </div>
                </nav>

                <main className="mx-auto max-w-3xl px-4 py-16">
                    <h1 className="text-4xl font-bold text-gray-900">Conference Coordinator Information System</h1>
                    <p className="mt-4 text-lg text-gray-700">
                        Track every paper from submission to the conference programme. Manage reviewers, enforce the
                        review rules, and keep authors, editors and the chair on the same page.
                    </p>

                    <div className="mt-8 grid grid-cols-1 gap-4 sm:grid-cols-2">
                        <div className="rounded border bg-white p-5">
                            <h2 className="font-semibold text-gray-900">Authors</h2>
                            <p className="mt-1 text-sm text-gray-600">
                                Submit a paper, track its status, upload a final version.
                            </p>
                        </div>
                        <div className="rounded border bg-white p-5">
                            <h2 className="font-semibold text-gray-900">Reviewers</h2>
                            <p className="mt-1 text-sm text-gray-600">
                                Set your preferred tracks and accept or decline assignments.
                            </p>
                        </div>
                        <div className="rounded border bg-white p-5">
                            <h2 className="font-semibold text-gray-900">Editors & chairs</h2>
                            <p className="mt-1 text-sm text-gray-600">
                                Assign reviewers, see reviews, record decisions, publish the programme.
                            </p>
                        </div>
                        <div className="rounded border bg-white p-5">
                            <h2 className="font-semibold text-gray-900">Workshops</h2>
                            <p className="mt-1 text-sm text-gray-600">
                                Propose, select, enrol. Built-in capacity limits.
                            </p>
                        </div>
                    </div>

                    <p className="mt-10 text-sm text-gray-500">
                        Seeded with one chair, two editors, eight reviewers, six authors and ten sample papers — all
                        accounts use the password <code className="rounded bg-gray-200 px-1 py-0.5">password</code>. See{' '}
                        <code>docs/ccis-spec.md</code> for the product specification.
                    </p>
                </main>
            </div>
        </>
    );
}
