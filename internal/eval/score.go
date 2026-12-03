// Package eval runs evaluators over identical cases and grades them
// deterministically.
package eval

import (
	"regexp"
	"strings"
)

// Status classifies a single graded response.
type Status string

const (
	Correct       Status = "correct"
	Wrong         Status = "wrong"
	Invalid       Status = "invalid"
	ProviderError Status = "provider_error"
)

// answerRe accepts a lone capital letter A-D, optionally wrapped as (A) or
// **A** and optionally followed by one period. Anything else is invalid.
var answerRe = regexp.MustCompile(`^(?:([A-D])|\(([A-D])\)|\*\*([A-D])\*\*)\.?$`)

// ParseAnswer returns the unambiguous choice in raw, if there is one.
func ParseAnswer(raw string) (string, bool) {
	m := answerRe.FindStringSubmatch(strings.TrimSpace(raw))
	if m == nil {
		return "", false
	}
	return m[1] + m[2] + m[3], true
}

// Grade compares one response with the reference answer.
func Grade(raw string, err error, expected string) (choice string, status Status) {
	if err != nil {
		return "", ProviderError
	}
	choice, ok := ParseAnswer(raw)
	switch {
	case !ok:
		return "", Invalid
	case choice == expected:
		return choice, Correct
	}
	return choice, Wrong
}
