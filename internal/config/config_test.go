package config

import (
	"strings"
	"testing"
)

func TestLoad(t *testing.T) {
	t.Setenv("PUBLIC_URL", "https://starter.example.org/")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.PublicURL != "https://starter.example.org" || c.AuthURL != "https://auth.example.org" {
		t.Fatalf("%+v", c)
	}
}

func TestRefusals(t *testing.T) {
	cases := map[string]map[string]string{
		"no public url":        {"PUBLIC_URL": ""},
		"placeholder":          {"PUBLIC_URL": "https://x.example.org", "EMAIL_BACKEND": "smtp", "SMTP_HOST": "h", "SMTP_USER": "u", "SMTP_PASS": "CHANGE_ME"},
		"smtp missing":         {"PUBLIC_URL": "https://x.example.org", "EMAIL_BACKEND": "smtp"},
		"bad backend":          {"PUBLIC_URL": "https://x.example.org", "EMAIL_BACKEND": "carrier-pigeon"},
		"bad from":             {"PUBLIC_URL": "http://127.0.0.1:8080", "EMAIL_BACKEND": "log", "EMAIL_FROM": "not an address"},
		"http on a server":     {"PUBLIC_URL": "http://starter.example.org"},
		"path":                 {"PUBLIC_URL": "https://starter.example.org/app"},
		"credentials":          {"PUBLIC_URL": "https://u:p@starter.example.org"},
		"query":                {"PUBLIC_URL": "https://starter.example.org/?x=1"},
		"log mail on a server": {"PUBLIC_URL": "https://starter.example.org", "EMAIL_BACKEND": "log", "EMAIL_FROM": "A <a@example.org>"},
	}
	for name, env := range cases {
		t.Run(name, func(t *testing.T) {
			for k, v := range env {
				t.Setenv(k, v)
			}
			if _, err := Load(); err == nil {
				t.Fatal("accepted")
			} else if name == "placeholder" && !strings.Contains(err.Error(), "SMTP_PASS") {
				t.Fatalf("error does not name the setting: %v", err)
			}
		})
	}
}

func TestLocalDevelopment(t *testing.T) {
	t.Setenv("PUBLIC_URL", "http://127.0.0.1:8080")
	t.Setenv("EMAIL_BACKEND", "log")
	t.Setenv("EMAIL_FROM", "Dev <dev@example.org>")
	if _, err := Load(); err != nil {
		t.Fatalf("local development settings refused: %v", err)
	}
}

// SITE_ORIGIN must be one origin alone: no wildcard, path or plain http off
// this computer.
func TestSiteOrigin(t *testing.T) {
	t.Setenv("PUBLIC_URL", "https://monitor.example.invalid")
	for _, bad := range []string{"*", "https://*.example.invalid", "https://backbar.example.invalid/path", "http://backbar.example.invalid", "backbar.example.invalid", "https://u:p@backbar.example.invalid"} {
		t.Setenv("SITE_ORIGIN", bad)
		if _, err := Load(); err == nil {
			t.Errorf("SITE_ORIGIN=%q was accepted", bad)
		}
	}
	for _, good := range []string{"https://backbar.example.invalid", "https://backbar.example.invalid:8443", "http://localhost:1313", ""} {
		t.Setenv("SITE_ORIGIN", good)
		if c, err := Load(); err != nil || c.SiteOrigin != good {
			t.Errorf("SITE_ORIGIN=%q: %v", good, err)
		}
	}
}
