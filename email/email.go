package email

import (
	"fmt"
	"net/smtp"
	"time"
)

const (
	smtpAddress = "localhost:1025"
	from        = "secure-alert-gateway@internal.net"
)

func SendAlert(incident string, eventTime time.Time) error {
	to := "duty-engineer@internal.net"
	subject := "CRITICAL ALERT: Security Gateway"

	message := fmt.Sprintf(
		"From: %s\r\n"+
			"To: %s\r\n"+
			"Subject: %s\r\n"+
			"MIME-Version: 1.0\r\n"+
			"Content-Type: text/plain; charset=UTF-8\r\n"+
			"\r\n"+
			"Критичне сповіщення від захищеного шлюзу.\r\n"+
			"Час отримання: %s\r\n"+
			"Інцидент: %s\r\n",
		from,
		to,
		subject,
		eventTime.Format(time.RFC3339),
		incident,
	)

	return smtp.SendMail(
		smtpAddress,
		nil,
		from,
		[]string{to},
		[]byte(message),
	)
}