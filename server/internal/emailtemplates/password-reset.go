package emailtemplates

import (
	"bytes"
	"html/template"
)

type PasswordResetData struct {
	FirstName string
	LastName  string
	Email     string
	IP        string
	Location  string
	UserAgent string
	VerifyURL string
}

func PasswordResetEmail(data PasswordResetData) (subject, htmlBody string, err error) {
	var buf bytes.Buffer
	if err := passwordResetTemplate.Execute(&buf, data); err != nil {
		return "", "", err
	}

	return "Reset your Trimium password", buf.String(), nil
}

var passwordResetTemplate = template.Must(template.New("password-reset").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>Reset your password</title>
</head>
<body style="margin:0;padding:0;background:#f4f5f7;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,Helvetica,Arial,sans-serif;color:#111827;">
  <table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="padding:40px 16px;">
    <tr>
      <td align="center">
        <table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="max-width:500px;background:#ffffff;border:1px solid #e5e7eb;border-radius:10px;padding:36px;">
          <tr>
            <td>
              <div style="font-size:20px;font-weight:700;color:#111827;margin-bottom:24px;">Trimium</div>
              <h1 style="margin:0 0 12px;font-size:22px;font-weight:600;color:#111827;">Reset your password</h1>
              <p style="margin:0 0 24px;font-size:15px;line-height:1.6;color:#4b5563;">
                Hi <strong style="color:#111827;">{{.FirstName}} {{.LastName}}</strong>,
                we received a request to reset the password for your Trimium account
                <strong style="color:#111827;">{{.Email}}</strong>.
                Click the button below to choose a new password.
              </p>
              <div style="margin:0 0 24px;text-align:center;">
                <a href="{{.VerifyURL}}" style="display:inline-block;padding:12px 24px;background:#111827;color:#ffffff;font-size:15px;font-weight:600;text-decoration:none;border-radius:8px;">Reset password</a>
              </div>
              <p style="margin:0 0 24px;font-size:14px;line-height:1.6;color:#b45309;background:#fffbeb;border:1px solid #fde68a;border-radius:8px;padding:14px;">
                Open this link on the same internet connection and in the same browser you used to request it.
                Otherwise it will not work.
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
                If you did not request a password reset, you can safely ignore this email.
                Your password will stay the same.
              </p>
            </td>
          </tr>
        </table>
      </td>
    </tr>
  </table>
</body>
</html>`))
