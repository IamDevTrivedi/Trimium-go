package main

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestSanitize(t *testing.T) {
	const key = "maxmind-license-key-1234567890"

	tests := []struct {
		name string
		key  string
		err  error
		want string
	}{
		{
			name: "key inside a download url",
			key:  key,
			err: fmt.Errorf(
				`download failed: Get "https://download.maxmind.com/app/geoip_download?edition_id=GeoLite2-City&license_key=%s&suffix=tar.gz": dial tcp: lookup host`,
				key,
			),
			want: `download failed: Get "https://download.maxmind.com/app/geoip_download?edition_id=GeoLite2-City&license_key=***&suffix=tar.gz": dial tcp: lookup host`,
		},
		{
			name: "key appears twice",
			key:  key,
			err:  errors.New("request for " + key + " failed for " + key),
			want: "request for *** failed for ***",
		},
		{
			name: "error without the key",
			key:  key,
			err:  errors.New("download failed: 401 Unauthorized"),
			want: "download failed: 401 Unauthorized",
		},
		{
			// Pin: sanitize replaces the key as written, so a key that the url carries percent-encoded stays visible.
			name: "key percent-encoded inside a download url",
			key:  "li+cense=key",
			err:  errors.New(`download failed: Get "https://download.maxmind.com/app/geoip_download?license_key=li%2Bcense%3Dkey"`),
			want: `download failed: Get "https://download.maxmind.com/app/geoip_download?license_key=li%2Bcense%3Dkey"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := sanitize(tt.err, tt.key)

			if got.Error() != tt.want {
				t.Errorf("expected error %q, got %q", tt.want, got.Error())
			}
			if strings.Contains(got.Error(), tt.key) {
				t.Errorf("expected the license key to be removed, got %q", got.Error())
			}
		})
	}
}
