package tagfmt

import (
	"regexp"
	"strings"
	"testing"
)

func TestValidate(t *testing.T) {
	valid := []string{
		"a1b2c3d",
		"build-123",
		"0",
		"v1-0-0",
		"latest",
		"dev",
		"release",
		"v1.11.5",
		"v1.11.5-rc.1",
		"release_2026",
		"1.0.0",
	}
	for _, tag := range valid {
		if err := Validate(tag); err != nil {
			t.Errorf("expected %q to be valid, got error: %v", tag, err)
		}
	}

	invalid := []string{
		"",
		"\n",
		"\r",
		"v1.11.5\nOTHER=1",
		"v1.11.5\rOTHER=1",
		"v1.11.5\r\nOTHER=1",
		"v1.11.5\x00",
		"v1.11.5\x1f",
		"v1.11.5\x7f",
		"v1.11.5\t1",
	}
	for _, tag := range invalid {
		if err := Validate(tag); err == nil {
			t.Errorf("expected %q to be invalid", tag)
		}
	}
}

func TestValidateWithPattern(t *testing.T) {
	semver := regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+(-[A-Za-z0-9.]+)?$`)

	for _, tag := range []string{"v1.11.5", "v1.11.5-rc.1"} {
		if err := ValidateWithPattern(tag, semver); err != nil {
			t.Errorf("expected %q to match %s, got error: %v", tag, semver.String(), err)
		}
	}

	for _, tag := range []string{"1.11.5", "latest", "release_2026"} {
		err := ValidateWithPattern(tag, semver)
		if err == nil {
			t.Errorf("expected %q to be rejected by %s", tag, semver.String())
			continue
		}
		if !strings.Contains(err.Error(), semver.String()) {
			t.Errorf("expected error for %q to contain pattern %q, got %q", tag, semver.String(), err.Error())
		}
	}

	// Baseline safety checks must still run even when a custom regex would
	// otherwise match empty strings or control characters.
	permissive := regexp.MustCompile(`(?s).*`)
	for _, tag := range []string{"", "v1.11.5\nOTHER=1", "v1.11.5\r", "v1.11.5\x00"} {
		if err := ValidateWithPattern(tag, permissive); err == nil {
			t.Errorf("expected %q to fail baseline check even with permissive pattern", tag)
		}
	}

	// Nil pattern falls back to baseline validation only.
	if err := ValidateWithPattern("v1.11.5", nil); err != nil {
		t.Errorf("expected nil pattern to accept v1.11.5, got %v", err)
	}
	if err := ValidateWithPattern("v1.11.5\n", nil); err == nil {
		t.Errorf("expected nil pattern to reject newline")
	}
}

func TestValidateDigest(t *testing.T) {
	valid := "sha256:" + strings.Repeat("a1", 32)
	err := ValidateDigest(valid)
	if err != nil {
		t.Errorf("expected %q to be valid, got error: %v", valid, err)
	}

	invalid := []string{
		"",
		"a1b2c3d",
		"sha256:" + strings.Repeat("a", 63),
		"sha256:" + strings.Repeat("a", 65),
		"sha256:" + strings.Repeat("A", 64),
		"sha512:" + strings.Repeat("a", 64),
		"repo@sha256:" + strings.Repeat("a", 64),
		"sha256:" + strings.Repeat("a", 64) + "\nOTHER=1",
		" sha256:" + strings.Repeat("a", 64),
	}
	for _, digest := range invalid {
		if err := ValidateDigest(digest); err == nil {
			t.Errorf("expected %q to be invalid", digest)
		}
	}
}
