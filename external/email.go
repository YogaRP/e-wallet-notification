package external

import (
	"ewallet-notification/helpers"

	"github.com/resend/resend-go/v3"
)

type Email struct {
	To      string
	From    string
	Subject string
	Body    string
}

//versi course pake gmail app password

// func (e *Email) SendEmail() error {
// 	mailer := gomail.NewMessage()
// 	mailer.SetHeader("To", e.To)
// 	mailer.SetHeader("From", helpers.GetEnv("SMTP_AUTH_EMAIL", ""))
// 	mailer.SetHeader("Subject", e.Subject)
// 	mailer.SetBody("text/html", e.Body)

// 	smtpPort := helpers.GetEnv("SMTP_PORT", "")
// 	intSmtPort, _ := strconv.Atoi(smtpPort)

// 	dialer := gomail.NewDialer(
// 		helpers.GetEnv("SMTP_HOST", ""),
// 		intSmtPort,
// 		helpers.GetEnv("SMTP_AUTH_EMAIL", ""),
// 		helpers.GetEnv("SMTP_AUTH_PASSWORD", ""),
// 	)

// 	err := dialer.DialAndSend(mailer)
// 	if err != nil {
// 		return err
// 	}

// 	return nil
// }

func (e *Email) SendEmail() error {
	apiKey := helpers.GetEnv("RESEND_API_KEY", "")

	client := resend.NewClient(apiKey)

	params := &resend.SendEmailRequest{
		From:    helpers.GetEnv("RESEND_FROM_EMAIL", ""),
		To:      []string{e.To},
		Subject: e.Subject,
		Html:    e.Body,
	}

	_, err := client.Emails.Send(params)
	if err != nil {
		return err
	}

	return nil
}
