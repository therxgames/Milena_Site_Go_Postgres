package services

import (
	"fmt"
	"github.com/emersion/go-sasl"
	"github.com/emersion/go-smtp"
	"log"
	"milena/internal/utils"
	"os"
	"strings"
)

type EmailTemplateItems struct {
	FirstName string
}

func RegisterMail(to string, firstName string) {
	go func(recipient string, name string) {
		from := os.Getenv("SMTP_EMAIL")
		password := os.Getenv("SMTP_PASS")
		host := os.Getenv("SMTP_HOST")
		port := os.Getenv("SMTP_PORT")

		smtpHost := fmt.Sprintf("%s:%s", host, port)

		auth := sasl.NewLoginClient(from, password)

		emailTemplateItems := EmailTemplateItems{
			FirstName: name,
		}

		tmplBytes, err := utils.RenderTemplate("internal/templates/register_mail.html", emailTemplateItems)

		if err != nil {
			log.Println(err)
		}

		msg := strings.NewReader(
			"From: Milena Dmitrieva " + from + "\r\n" +
				"To: " + recipient + "\r\n" +
				"Subject: Success registration\r\n" +
				"MIME-Version: 1.0\r\n" +
				"Content-Type: text/html; charset=UTF-8\r\n" +
				"\r\n" +
				string(tmplBytes),
		)

		err = smtp.SendMailTLS(smtpHost, auth, from, []string{recipient}, msg)

		if err != nil {
			log.Println("Ошибка отправки письма:", err)
			return
		}

		fmt.Println("Письмо успешно отправлено!")
	}(to, firstName)
}
