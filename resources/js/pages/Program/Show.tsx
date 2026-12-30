import AppLayout from '../../shared/AppLayout';

interface User {
    id: number;
    name: string;
    email: string;
    role: string;
    affiliation: string | null;
}

interface Track {
    id: number;
    name: string;
}

interface Venue {
    id: number;
    name: string;
}

interface Paper {
    id: number;
    title: string;
    authors?: { name: string }[];
}

interface ScheduleEntry {
    id: number;
    paper_id: number;
    position: number;
}

interface ProgramSession {
    id: number;
    track_id: number;
    venue_id: number | null;
    title: string;
    starts_at: string;
    ends_at: string;
    track?: Track;
    venue?: Venue;
    schedule_entries?: ScheduleEntry[];
}

interface Props {
    user: User;
    sessions: ProgramSession[];
    papers: Record<string, Paper>;
}

export default function Show({ user, sessions, papers }: Props) {
    return (
        <AppLayout user={user} title="Conference Programme">
            <div className="flex items-center justify-between">
                <h2 className="text-2xl font-bold text-gray-900">Conference Programme</h2>
                <button
                    type="button"
                    onClick={() => window.print()}
                    className="rounded border border-gray-300 bg-white px-3 py-1.5 text-sm text-gray-700 hover:bg-gray-50 print:hidden"
                >
                    Print
                </button>
            </div>

            {sessions.length === 0 && <p className="mt-4 text-gray-500">The programme has not been published yet.</p>}

            <div className="mt-4 space-y-6">
                {sessions.map((session) => (
                    <article key={session.id} className="rounded border bg-white p-4 print:break-inside-avoid">
                        <header className="border-b pb-2">
                            <h3 className="text-lg font-semibold text-gray-900">{session.title}</h3>
                            <p className="text-sm text-gray-600">
                                {session.track?.name} · {new Date(session.starts_at).toLocaleString()} –{' '}
                                {new Date(session.ends_at).toLocaleString()} · {session.venue?.name ?? 'Venue TBA'}
                            </p>
                        </header>
                        <ol className="mt-3 list-decimal space-y-2 pl-5">
                            {(session.schedule_entries ?? []).map((entry) => {
                                const paper = papers[entry.paper_id];
                                return (
                                    <li key={entry.id} className="text-gray-800">
                                        <div className="font-medium">{paper?.title ?? `(paper ${entry.paper_id})`}</div>
                                        {paper?.authors && paper.authors.length > 0 && (
                                            <div className="text-sm text-gray-600">
                                                {paper.authors.map((a) => a.name).join(', ')}
                                            </div>
                                        )}
                                    </li>
                                );
                            })}
                            {(session.schedule_entries ?? []).length === 0 && (
                                <li className="list-none text-gray-500">No papers scheduled.</li>
                            )}
                        </ol>
                    </article>
                ))}
            </div>
        </AppLayout>
    );
}
