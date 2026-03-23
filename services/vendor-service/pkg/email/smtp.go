package email

import (
	"bytes"
	"fmt"
	"html/template"
	"net/smtp"
	"strings"

	"github.com/iqmalr/iqmalr-pedia/vendor-service/config"
)

type SmtpClient struct {
	Host     string
	Port     int
	User     string
	Password string
	From     string
}

func NewSmtpClient(cfg config.SMTPConfig) *SmtpClient {
	return &SmtpClient{
		Host:     strings.TrimSpace(cfg.Host),
		Port:     cfg.Port,
		User:     strings.TrimSpace(cfg.User),
		Password: strings.TrimSpace(cfg.Password),
		From:     strings.TrimSpace(cfg.From),
	}
}

func (c *SmtpClient) Send(to, subject, bodyHTML string) error {
	if c.Host == "" || c.Port <= 0 {
		return fmt.Errorf("smtp: invalid host or port")
	}
	if c.User == "" || c.Password == "" {
		return fmt.Errorf("smtp: missing credentials")
	}
	if c.From == "" {
		return fmt.Errorf("smtp: missing from address")
	}
	to = strings.TrimSpace(to)
	if to == "" {
		return fmt.Errorf("smtp: empty recipient")
	}

	auth := smtp.PlainAuth("", c.User, c.Password, c.Host)
	addr := fmt.Sprintf("%s:%d", c.Host, c.Port)
	msg, err := buildHTMLMessage(c.From, to, subject, bodyHTML)
	if err != nil {
		return err
	}
	return smtp.SendMail(addr, auth, c.From, []string{to}, msg)
}

func buildHTMLMessage(from, to, subject, bodyHTML string) ([]byte, error) {
	subject = strings.ReplaceAll(subject, "\r", "")
	subject = strings.ReplaceAll(subject, "\n", " ")
	var buf bytes.Buffer
	buf.WriteString("From: ")
	buf.WriteString(from)
	buf.WriteString("\r\nTo: ")
	buf.WriteString(to)
	buf.WriteString("\r\nSubject: ")
	buf.WriteString(subject)
	buf.WriteString("\r\nMIME-Version: 1.0\r\n")
	buf.WriteString("Content-Type: text/html; charset=UTF-8\r\n")
	buf.WriteString("\r\n")
	buf.WriteString(bodyHTML)
	return buf.Bytes(), nil
}

var invitationEmailTmpl = template.Must(template.New("invitation").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
	<meta charset="UTF-8" />
	<title>Team invitation</title>
</head>
<body style="font-family: system-ui, sans-serif; line-height: 1.5; color: #222;">
	<h1>You are invited to join {{.VendorName}}</h1>
	<p>You have been invited to join this vendor team on IqmalrPedia.</p>
	<p><a href="{{.InviteURL}}" style="color: #0b57d0;">Click here to accept</a></p>
	<p style="font-size: 12px; color: #666;">If the button does not work, copy this link:<br />{{.InviteURL}}</p>
</body>
</html>`))

type InvitationNotifier struct {
	Client     *SmtpClient
	AppBaseURL string
}

func (n *InvitationNotifier) SendInvitationEmail(recipientEmail, vendorName, invitationToken string) error {
	if n == nil || n.Client == nil {
		return fmt.Errorf("email: smtp client not configured")
	}
	base := strings.TrimRight(strings.TrimSpace(n.AppBaseURL), "/")
	if base == "" {
		base = "http://localhost:3000"
	}
	inviteURL := base + "/invite?token=" + strings.TrimSpace(invitationToken)

	var body bytes.Buffer
	data := struct {
		VendorName string
		InviteURL  string
	}{
		VendorName: vendorName,
		InviteURL:  inviteURL,
	}
	if err := invitationEmailTmpl.Execute(&body, data); err != nil {
		return err
	}
	subject := fmt.Sprintf("You are invited to join %s", vendorName)
	return n.Client.Send(recipientEmail, subject, body.String())
}
