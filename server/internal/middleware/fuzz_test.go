package middleware

import (
	"net"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func FuzzUserAgentAndIP(f *testing.F) {
	gin.SetMode(gin.TestMode)

	f.Add("", "")
	f.Add("Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 Chrome/120.0.0.0 Safari/537.36", "203.0.113.10")
	f.Add("Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) Mobile/15E148", "127.0.0.1")
	f.Add("Mozilla/5.0 (iPad; CPU OS 17_0 like Mac OS X) AppleWebKit/605.1.15", "::1")
	f.Add("Googlebot/2.1 (+http://www.google.com/bot.html)", "0.0.0.0")
	f.Add("curl/8.5.0", "::")
	f.Add("   ", "not-an-ip")
	f.Add("Device/1.0 (OS/2.0)", "2001:db8::1")
	f.Add("a/b (c; d) e/f", "fe80::1%eth0")

	f.Fuzz(func(t *testing.T, ua, rawIP string) {
		info := parseUA(ua)
		if info == nil {
			t.Fatal("parseUA returned nil")
		}
		if info.Raw != ua {
			t.Errorf("parseUA.Raw = %q, want %q", info.Raw, ua)
		}

		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Set(ReqUAKey, info)
		if got := GetStringRequestUA(c); got == "" {
			t.Errorf("GetStringRequestUA returned empty string for UA %q", ua)
		}

		resolved := resolveIP(rawIP)
		if resolved == "" {
			t.Errorf("resolveIP(%q) returned empty string", rawIP)
		}
		if net.ParseIP(resolved) == nil {
			t.Errorf("resolveIP(%q) returned invalid IP %q", rawIP, resolved)
		}
	})
}
