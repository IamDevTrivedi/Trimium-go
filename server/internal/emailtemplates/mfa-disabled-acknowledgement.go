package emailtemplates

import (
	"bytes"
	"html/template"
)

type MFADisabledAcknowledgementData struct {
	FirstName  string
	LastName   string
	Email      string
	DeviceName string
	IP         string
	Location   string
	UserAgent  string
}

func MFADisabledAcknowledgementEmail(data MFADisabledAcknowledgementData) (subject, htmlBody string, err error) {
	var buf bytes.Buffer
	if err := mfaDisabledAcknowledgementTemplate.Execute(&buf, data); err != nil {
		return "", "", err
	}

	return "MFA is turned off on your Trimium account", buf.String(), nil
}

var mfaDisabledAcknowledgementTemplate = template.Must(template.New("mfa-disabled-acknowledgement").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>MFA is turned off on your account</title>
</head>
<body style="margin:0;padding:0;background:#f4f5f7;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,Helvetica,Arial,sans-serif;color:#111827;">
  <table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="padding:40px 16px;">
    <tr>
      <td align="center">
        <table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="max-width:500px;background:#ffffff;border:1px solid #e5e7eb;border-radius:10px;padding:36px;">
          <tr>
            <td>
              <div style="font-size:20px;font-weight:700;color:#111827;margin-bottom:24px;">Trimium</div>
              <h1 style="margin:0 0 12px;font-size:22px;font-weight:600;color:#111827;">Multi-factor authentication is turned off</h1>
              <p style="margin:0 0 20px;font-size:15px;line-height:1.6;color:#4b5563;">
                Hi <strong style="color:#111827;">{{.FirstName}} {{.LastName}}</strong>,
              </p>
              <p style="margin:0 0 20px;font-size:15px;line-height:1.6;color:#4b5563;">
                Multi-factor authentication was just turned off for your Trimium account
                <strong style="color:#111827;">{{.Email}}</strong>.
                The authenticator <strong style="color:#111827;">{{.DeviceName}}</strong> was removed and its recovery codes are no longer valid.
                You will not be asked for a code the next time you sign in.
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
                If this was you, you can safely ignore this email.
                If you did not turn off multi-factor authentication, secure your email account and reset your Trimium password.
              </p>
            </td>
          </tr>
        </table>
      </td>
    </tr>
  </table>
</body>
</html>`))
