package smtp

import "context"

type SMTPClient interface {
	SendMail(ctx context.Context, to string, templateKey string, title string, data interface{}) error
}
