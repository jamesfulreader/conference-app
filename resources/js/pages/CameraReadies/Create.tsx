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
            submitUrl={`/papers/${paper.id}/camera-ready`}
            title="Upload camera-ready PDF"
            description="Upload the final version of your accepted paper."
            buttonLabel="Upload camera-ready"
        />
    );
}
