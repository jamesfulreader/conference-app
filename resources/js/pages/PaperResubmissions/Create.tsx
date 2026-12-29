import UploadPdf from '../shared/UploadPdf';
import type { Paper, User } from '../../types';

interface Props {
    user: User;
    paper: Paper;
}

export default function Create({ user, paper }: Props) {
    return (
        <UploadPdf
            user={user}
            paper={paper}
            submitUrl={`/papers/${paper.id}/resubmissions`}
            title="Submit revised paper"
            description="Upload a new PDF for your returned paper. The editors will assign new reviewers."
            buttonLabel="Submit revision"
        />
    );
}
