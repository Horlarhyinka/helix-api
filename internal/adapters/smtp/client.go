package smtp

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"helix-api/internal/config"
	iSMTP "helix-api/internal/interfaces/smtp"
	"html/template"
	"net/smtp"
	"strings"
)

type SMTPClient struct {
	sendAddr string
	auth     *smtp.Auth
	from     string
}

func NewSMTPClient(cfg config.SMTPConfig) iSMTP.SMTPClient {
	auth := smtp.PlainAuth("", cfg.User, cfg.Password, cfg.Host)
	return &SMTPClient{
		auth:     &auth,
		sendAddr: fmt.Sprintf("%s:%s", cfg.Host, cfg.Port),
		from:     cfg.From,
	}
}

func (c *SMTPClient) SendMail(ctx context.Context, to string, templateID string, title string, data interface{}) error {
	tmpl, err := template.ParseFS(templatesFS, fmt.Sprintf("templates/%s.html", strings.ToLower(templateID)))
	if err != nil {
		var tmplErr *template.Error
		if errors.As(err, &tmplErr) {
			if tmplErr.ErrorCode == template.ErrNoSuchTemplate {
				return iSMTP.ErrTemplateNotFound
			}
		}
		return err
	}
	var body bytes.Buffer
	if err := tmpl.Execute(&body, data); err != nil {
		return iSMTP.ErrTemplateDataParseErr
	}
	headers := fmt.Sprintf(
		"From: %s\r\n"+
			"To: %s\r\n"+
			"MIME-Version: 1.0\r\n"+
			"Content-Type: text/html; charset=\"UTF-8\"\r\n\r\n",
		c.from,
		to,
	)
	message := append([]byte(headers), body.Bytes()...)
	return smtp.SendMail(c.sendAddr, *c.auth, c.from, []string{to}, message)
}
