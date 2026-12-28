// Package mail sends account email over SMTP, or logs it in development.
package mail

import (
	"fmt"
	"log/slog"
	"mime"
	"net"
	netmail "net/mail"
	"net/smtp"
	"strings"
)

type Sender interface {
	Send(to, subject, body string) error
}

// Log prints messages rather than sending them, so links can be followed locally.
type Log struct{}

func (Log) Send(to, subject, body string) error {
	slog.Info("email (not sent, SMTP_ADDR is unset)", "to", to, "subject", subject, "body", body)
	return nil
}

// SMTP sends with STARTTLS when the server offers it. net/smtp refuses to send
// credentials over an unencrypted connection to a remote host.
type SMTP struct{ Addr, User, Pass, From string }

func (s SMTP) Send(to, subject, body string) error {
	from, err := netmail.ParseAddress(s.From)
	if err != nil {
		return fmt.Errorf("MAIL_FROM: %w", err)
	}
	host, _, err := net.SplitHostPort(s.Addr)
	if err != nil {
		return fmt.Errorf("SMTP_ADDR: %w", err)
	}
	var auth smtp.Auth
	if s.User != "" {
		auth = smtp.PlainAuth("", s.User, s.Pass, host)
	}
	msg := strings.Join([]string{
		"From: " + from.String(),
		"To: " + (&netmail.Address{Address: to}).String(),
		"Subject: " + mime.QEncoding.Encode("utf-8", subject),
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=utf-8",
		"", strings.ReplaceAll(body, "\n", "\r\n"),
	}, "\r\n")
	return smtp.SendMail(s.Addr, auth, from.Address, []string{to}, []byte(msg))
}
