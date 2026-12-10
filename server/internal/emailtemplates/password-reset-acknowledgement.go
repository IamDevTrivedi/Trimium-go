package emailtemplates

import (
	"bytes"
	"html/template"
)

type PasswordResetAcknowledgementData struct {
	FirstName string
	LastName  string
	Email     string
	IP        string
	Location  string
	UserAgent string
}

func PasswordResetAcknowledgementEmail(data PasswordResetAcknowledgementData) (subject, htmlBody string, err error) {
	var buf bytes.Buffer
	if err := passwordResetAcknowledgementTemplate.Execute(&buf, data); err != nil {
		return "", "", err
	}

	return "Your Trimium password was reset", buf.String(), nil
}

var passwordResetAcknowledgementTemplate = template.Must(template.New("password-reset-acknowledgement").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>Your password was reset</title>
</head>
<body style="margin:0;padding:0;background:#f4f5f7;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,Helvetica,Arial,sans-serif;color:#111827;">
  <table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="padding:40px 16px;">
    <tr>
      <td align="center">
        <table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="max-width:500px;background:#ffffff;border:1px solid #e5e7eb;border-radius:10px;padding:36px;">
          <tr>
            <td>
              <div style="font-size:20px;font-weight:700;color:#111827;margin-bottom:24px;">Trimium</div>
              <h1 style="margin:0 0 12px;font-size:22px;font-weight:600;color:#111827;">Your password was reset</h1>
              <p style="margin:0 0 20px;font-size:15px;line-height:1.6;color:#4b5563;">
                Hi <strong style="color:#111827;">{{.FirstName}} {{.LastName}}</strong>,
              </p>
              <p style="margin:0 0 20px;font-size:15px;line-height:1.6;color:#4b5563;">
                The password for your Trimium account
                <strong style="color:#111827;">{{.Email}}</strong>
                was just reset. Every session of your account was signed out, so log in again with the new password.
              </p>
              <div style="margin:24px 0;padding:16px;background:#f9fafb;border-radius:8px;border:1px solid #f3f4f6;">
                <p style="margin:0 0 10px;font-size:12px;font-weight:600;color:#6b7280;text-transform:uppercase;letter-spacing:0.5px;">Request Details</p>
                <table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="font-size:13px;color:#374151;line-height:1.6;">
                  <tr>
                    <td style="padding:2px 0;color:#6b7280;width:90px;">IP Address:</td>
                    <td style="padding:2px 0;font-weight:500;">{{.IP}}</td>
                  </tr>
                  <tr>
                    <td style="padding:2px 0;color:#6b7280;">Location:</td>
                    <td style="padding:2px 0;font-weight:500;">{{.Location}}</td>
                  </tr>
                  <tr>
                    <td style="padding:2px 0;color:#6b7280;">Device:</td>
                    <td style="padding:2px 0;font-weight:500;">{{.UserAgent}}</td>
                  </tr>
                </table>
              </div>
              <p style="margin:24px 0 0;font-size:13px;line-height:1.5;color:#9ca3af;border-top:1px solid #f3f4f6;padding-top:16px;">
                If you did not reset your password, secure your email account and reset your Trimium password again.
              </p>
            </td>
          </tr>
        </table>
      </td>
    </tr>
  </table>
</body>
</html>`))
