package sys

import "testing"

func TestParseOSReleasePretty(t *testing.T) {
	sample := `NAME="Ubuntu"
VERSION_ID="24.04"
PRETTY_NAME="Ubuntu 24.04.1 LTS"
ID=ubuntu`
	if got := ParseOSReleasePretty(sample); got != "Ubuntu 24.04.1 LTS" {
		t.Fatalf("unexpected PRETTY_NAME: %q", got)
	}

	fallback := `NAME="Arch Linux"
VERSION_ID="rolling"`
	if got := ParseOSReleasePretty(fallback); got != "Arch Linux rolling" {
		t.Fatalf("unexpected fallback OS string: %q", got)
	}
}

func TestGetDeviceInfoNonEmpty(t *testing.T) {
	hwid, verOS, model := GetDeviceInfo()
	if hwid == "" || verOS == "" || model == "" {
		t.Fatalf("expected non-empty device info, got hwid=%q verOS=%q model=%q", hwid, verOS, model)
	}
}
