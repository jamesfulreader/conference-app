package notifications

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/mail"
	"go.laravel.com/notification"

	"app/models"
)

type PaperDecision struct {
	Paper            models.Paper
	Decision         string // "accept", "reject", or "revise"
	EditorNote       string // optional editor note (decision_note)
	CommentsToAuthor string // aggregated reviewer comments_to_author, blind
}

// Messages builds the email. Authors only ever see the editor's note and the
// aggregated reviewer comments — never reviewer identities or confidential
// comments to editor (rule 10).
func (n PaperDecision) Messages(_ context.Context, _ notification.Routes) (notification.Messages, error) {
	verb := map[string]string{
		"accept": "accepted",
		"reject": "rejected",
		"revise": "returned for revision",
	}[n.Decision]

	if verb == "" {
		verb = n.Decision
	}

	body := fmt.Sprintf(
		"The editors have %s your paper %q for the International Conference on Green IS.\n\n",
		verb, n.Paper.Title,
	)

	if strings.TrimSpace(n.EditorNote) != "" {
		body += "Editor's note:\n\n" + n.EditorNote + "\n\n"
	}

	if strings.TrimSpace(n.CommentsToAuthor) != "" {
		body += "Reviewer comments to author:\n\n" + n.CommentsToAuthor + "\n\n"
	}

	body += "Open the CCIS dashboard for next steps."

	return notification.Messages{
		Mail: mail.Message{
			Subject: fmt.Sprintf("CCIS: paper %s — %s", verb, n.Paper.Title),
			Text:    body,
		},
	}, nil
}
