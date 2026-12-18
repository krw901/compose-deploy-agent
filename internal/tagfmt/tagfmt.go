// Package tagfmt validates deploy image references (tags and digests)
// against the allowed character formats.
package tagfmt

import (
	"errors"
	"fmt"
	"regexp"
	"unicode"
)

// digestPattern accepts only lowercase sha256 content digests. Anything else
// (other algorithms, uppercase hex, a "repo@" prefix) is rejected, so a
// value that passes can be written into .env and interpolated into
// "repo@${VAR}" without any chance of injecting another line or reference.
var digestPattern = regexp.MustCompile(`^sha256:[a-f0-9]{64}$`)

// Validate returns an error if tag is empty or contains newlines or control
// characters.
func Validate(tag string) error {
	if tag == "" {
		return errors.New("tag must not be empty")
	}
	for _, r := range tag {
		if unicode.IsControl(r) {
			return fmt.Errorf("tag %q must not contain newlines or control characters", tag)
		}
	}
	return nil
}

// ValidateWithPattern validates tag against the baseline safety checks and,
// when pattern is non-nil, requires tag to match pattern.
func ValidateWithPattern(tag string, pattern *regexp.Regexp) error {
	if err := Validate(tag); err != nil {
		return err
	}
	if pattern != nil && !pattern.MatchString(tag) {
		return fmt.Errorf("tag %q does not match required format %s", tag, pattern.String())
	}
	return nil
}

// ValidateDigest returns an error if digest is not "sha256:<64 lowercase hex>".
func ValidateDigest(digest string) error {
	if !digestPattern.MatchString(digest) {
		return fmt.Errorf("digest %q does not match required format %s", digest, digestPattern.String())
	}
	return nil
}
