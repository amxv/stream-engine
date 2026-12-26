package upgrade

import (
	"os"
	"strings"
	"testing"
)

// The website serves install.sh and install.ps1. GitHub answers the same path with a 404.
func TestInstallersComeFromTheWebsite(t *testing.T) {
	config, err := os.ReadFile("../../docs/astro.config.mjs")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(config), `site: "`+installerBase+`"`) {
		t.Fatalf("%s is not the address of the website", installerBase)
	}
	for _, name := range []string{"install.sh", "install.ps1"} {
		if _, err := os.Stat("../../docs/public/" + name); err != nil {
			t.Fatal(err)
		}
	}
}

func TestSemverAndRedirectValidation(t *testing.T) {
	tests := []struct {
		latest, current string
		expect          bool
	}{
		{"1.2.0", "1.1.9", true}, {"1.2.1", "1.2.1", false},
		{"1.2.0", "1.3.0", false}, {"2.0.0", "1.99.99", true},
	}
	for _, test := range tests {
		got, err := newer(test.latest, test.current)
		if err != nil || got != test.expect {
			t.Fatalf("%v: %v %v", test, got, err)
		}
	}
	for _, invalid := range []string{"dev", "1.2", "1.2.3-beta", "1.2.3.4"} {
		if _, err := parseVersion(invalid); err == nil {
			t.Fatalf("accepted bad version %q", invalid)
		}
	}
	tag, err := tagFromLocation("https://github.com/amxv/stream-engine/releases/tag/v1.2.3")
	if err != nil || tag != "1.2.3" {
		t.Fatalf("valid release redirect: %q %v", tag, err)
	}
	for _, invalid := range []string{
		"https://evil.example/releases/tag/v1.2.3",
		"https://github.com/another/repo/releases/tag/v1.2.3",
		"https://github.com/amxv/stream-engine/releases/tag/v1.2.3?bad=1",
		"https://github.com/amxv/stream-engine/releases/tag/v1.2.3-rc1",
	} {
		if _, err := tagFromLocation(invalid); err == nil {
			t.Fatalf("accepted %s", invalid)
		}
	}
}
