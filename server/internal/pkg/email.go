package pkg

import (
	"bytes"
	"html/template"
	"log"
	"net/mail"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/resend/resend-go/v3"
)

type Email struct {
	Recipient string
}

// sends email to mails of all categories using resend
func (e *Email) sendMailHTML(html, subject string) error {
	return e.sendMail("BiTE <"+os.Getenv("RESEND_SENDER_EMAIL")+">", "support@bitcoinhighschool.com", html, subject)
}

// sendMail sends through Resend with a chosen From line (on a domain verified
// in Resend: contact.bitcoinhighschool.com) and Reply-To address.
func (e *Email) sendMail(from, replyTo, html, subject string) error {
	resendApiKey := os.Getenv("RESEND_API_KEY")

	client := resend.NewClient(resendApiKey)

	params := &resend.SendEmailRequest{
		From:    from,
		To:      []string{e.Recipient},
		Html:    html,
		Subject: subject,
		// Cc:      []string{"cc@example.com"},
		// Bcc:     []string{"bcc@example.com"},
		ReplyTo: replyTo,
	}

	sent, err := client.Emails.Send(params)
	if err != nil {
		log.Println(err.Error())
		return err
	}
	log.Println(sent.Id)

	return nil
}

func (u *Email) send(html, subject string) error {
	if err := u.sendMailHTML(html, subject); err != nil {
		log.Println(err)
		return err
	}

	return nil
}

func (e *Email) SendResetPassword(name, OTP, subject string) error {
	data := struct {
		Subject string
		Name    string
		OTP     string
		Year    string
	}{
		Subject: subject,
		Name:    name,
		OTP:     OTP,
		Year:    strconv.Itoa(time.Now().Year()),
	}

	var body bytes.Buffer

	templatePath, err := filepath.Abs("./internal/templates/email/reset-password.html")
	if err != nil {
		log.Println("Error finding absolute path:", err)
		return err
	}

	tmpl, err := template.ParseFiles(templatePath)
	if err != nil {
		log.Println("Error parsing template:", err)
		return err
	}

	err = tmpl.Execute(&body, data)
	if err != nil {
		log.Println("Error executing template:", err)
		return err
	}

	if err := e.send(body.String(), subject); err != nil {
		log.Println("Error sending email:", err)
		return err
	}

	return nil
}

func (e *Email) SendOPT(name, OPT, subject string) error {
	data := struct {
		Subject string
		Name    string
		OPT     string
		Year    string
	}{
		Subject: subject,
		Name:    name,
		OPT:     OPT,
		Year:    strconv.Itoa(time.Now().Year()),
	}

	var body bytes.Buffer

	templatePath, err := filepath.Abs("./internal/templates/email/opt.html")
	if err != nil {
		log.Println("Error finding absolute path:", err)
		return err
	}

	tmpl, err := template.ParseFiles(templatePath)
	if err != nil {
		log.Println("Error parsing template:", err)
		return err
	}

	err = tmpl.Execute(&body, data)
	if err != nil {
		log.Println("Error executing template:", err)
		return err
	}

	if err := e.send(body.String(), subject); err != nil {
		log.Println("Error sending email:", err)
		return err
	}

	return nil
}

type RewardInfo struct {
	QuizTitle  string
	SatsAmount int64
}

func (e *Email) SendSatsRewardNotification(name string, rewards []RewardInfo, subject string) error {
	data := struct {
		Subject string
		Name    string
		Rewards []RewardInfo
		Year    string
	}{
		Subject: subject,
		Name:    name,
		Rewards: rewards,
		Year:    strconv.Itoa(time.Now().Year()),
	}

	var body bytes.Buffer

	templatePath, err := filepath.Abs("./internal/templates/email/sats-reward-notification.html")
	if err != nil {
		log.Println("Error finding absolute path:", err)
		return err
	}

	tmpl, err := template.ParseFiles(templatePath)
	if err != nil {
		log.Println("Error parsing template:", err)
		return err
	}

	err = tmpl.Execute(&body, data)
	if err != nil {
		log.Println("Error executing template:", err)
		return err
	}

	if err := e.send(body.String(), subject); err != nil {
		log.Println("Error sending email:", err)
		return err
	}

	return nil
}

var contactMessageTmpl = template.Must(template.New("contact").Parse(`<div style="font-family: Helvetica, sans-serif; font-size: 15px; line-height: 1.5; color: #222">
<p style="margin: 0 0 12px">New message from the <strong>BitcoinHighSchool.com</strong> Contact page.</p>
<table role="presentation" style="border-collapse: collapse; margin-bottom: 16px">
<tr><td style="padding: 4px 12px 4px 0; color: #777">Name</td><td style="padding: 4px 0">{{ .Name }}</td></tr>
<tr><td style="padding: 4px 12px 4px 0; color: #777">Email</td><td style="padding: 4px 0">{{ .Email }}</td></tr>
<tr><td style="padding: 4px 12px 4px 0; color: #777">Subject</td><td style="padding: 4px 0">{{ .Subject }}</td></tr>
</table>
<div style="white-space: pre-wrap; border-left: 3px solid #ffa938; padding: 8px 12px; background: #fafafa">{{ .Message }}</div>
<p style="margin: 16px 0 0; color: #777; font-size: 13px">Reply to this email to answer {{ .Name }} directly.</p>
</div>`))

// SendContactMessage forwards a Contact page message to e.Recipient, with the
// visitor's address as Reply-To so a reply goes straight back to them.
func (e *Email) SendContactMessage(name, fromEmail, subject, message string) error {
	html, err := RenderContactMessage(name, fromEmail, subject, message)
	if err != nil {
		return err
	}
	from := "BiTE Contact Form <" + os.Getenv("RESEND_SENDER_EMAIL") + ">"
	replyTo := (&mail.Address{Name: name, Address: fromEmail}).String()
	return e.sendMail(from, replyTo, html, "[Contact] "+subject)
}

// RenderContactMessage builds the email body; what the visitor typed is escaped.
func RenderContactMessage(name, fromEmail, subject, message string) (string, error) {
	var body bytes.Buffer
	data := struct{ Name, Email, Subject, Message string }{name, fromEmail, subject, message}
	if err := contactMessageTmpl.Execute(&body, data); err != nil {
		return "", err
	}
	return body.String(), nil
}

// MathsWalletsLaunchFrom is who the Maths Wallets launch email comes from
// (it must be on contact.bitcoinhighschool.com, the domain verified in Resend).
// Replies go to support@bitcoinhighschool.com like every BiTE email.
func MathsWalletsLaunchFrom() string {
	if from := os.Getenv("MATHS_WALLETS_EMAIL_FROM"); from != "" {
		return from
	}
	return "BiTE Support <support@contact.bitcoinhighschool.com>"
}

// MathsWalletsLaunchSubject is the launch email's subject line.
const MathsWalletsLaunchSubject = "Can you hack a Bitcoin wallet? Maths Wallets is live on BiTE"

// RenderMathsWalletsLaunch fills in the launch email for one person.
func RenderMathsWalletsLaunch(name string) (string, error) {
	data := struct {
		Subject string
		Name    string
		Year    string
	}{
		Subject: MathsWalletsLaunchSubject,
		Name:    name,
		Year:    strconv.Itoa(time.Now().Year()),
	}
	templatePath, err := filepath.Abs("./internal/templates/email/maths-wallets-launch.html")
	if err != nil {
		return "", err
	}
	tmpl, err := template.ParseFiles(templatePath)
	if err != nil {
		return "", err
	}
	var body bytes.Buffer
	if err := tmpl.Execute(&body, data); err != nil {
		return "", err
	}
	return body.String(), nil
}

// SendMathsWalletsLaunch sends the Maths Wallets launch email.
func (e *Email) SendMathsWalletsLaunch(name string) error {
	html, err := RenderMathsWalletsLaunch(name)
	if err != nil {
		log.Println("Error rendering launch email:", err)
		return err
	}
	return e.sendMail(MathsWalletsLaunchFrom(), "support@bitcoinhighschool.com", html, MathsWalletsLaunchSubject)
}
