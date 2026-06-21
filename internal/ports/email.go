package ports

import "context"

type EmailSender interface {
	SendInvite(ctx context.Context, email string, teamName string) error
}
