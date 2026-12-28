package validate

import (
	"net/mail"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
	"golang.org/x/text/unicode/norm"

	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
)

type Fields struct {
	problems []problem.Field
}

func (f *Fields) Add(field, detail string) {
	f.problems = append(f.problems, problem.Field{Field: field, Detail: detail})
}

func (f *Fields) Err() error {
	if len(f.problems) == 0 {
		return nil
	}
	return problem.Invalid(f.problems...)
}

func (f *Fields) Name(field, value string) string {
	value = strings.TrimSpace(value)
	if n := utf8.RuneCountInString(value); n < 1 || n > 100 {
		f.Add(field, "must have 1 to 100 characters")
	} else if strings.ContainsFunc(value, unicode.IsControl) {
		f.Add(field, "must not contain control characters")
	}
	return value
}

func (f *Fields) Description(field, value string) string {
	value = strings.TrimSpace(value)
	if utf8.RuneCountInString(value) > 500 {
		f.Add(field, "must have at most 500 characters")
	}
	return value
}

var slugPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*[a-z0-9]$`)

func (f *Fields) Slug(field, value string, low, high int) string {
	switch {
	case len(value) < low || len(value) > high || !slugPattern.MatchString(value):
		f.Add(field, "must have lowercase letters, digits and inner hyphens only, and a valid length")
	case UUID(value):
		f.Add(field, "must not look like a UUID")
	}
	return value
}

func (f *Fields) Email(field, value string) string {
	typed := strings.TrimSpace(value)
	value = strings.ToLower(typed)
	parsed, err := mail.ParseAddress(value)
	switch {
	case err != nil || parsed.Address != value || len(value) > 254:
		f.Add(field, "must be an email address")
	case !norm.NFKC.IsNormalString(typed) || strings.ContainsFunc(typed, becomesASCII):
		f.Add(field, "has a character that looks like another one")
	case strings.ContainsFunc(typed, invisible):
		f.Add(field, "has a character that cannot be seen")
	}
	return value
}

const blanks = "\u2800\U00013441\U00013442\U00016FE4\U0001D159"

func invisible(r rune) bool {
	return !unicode.IsPrint(r) || unicode.In(r, unicode.Other_Default_Ignorable_Code_Point, unicode.Variation_Selector) || strings.ContainsRune(blanks, r)
}

func becomesASCII(r rune) bool {
	return r > unicode.MaxASCII && unicode.ToLower(r) <= unicode.MaxASCII
}

func UUID(value string) bool {
	return len(value) == 36 && uuid.Validate(value) == nil
}
