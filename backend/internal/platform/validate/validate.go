package validate

import (
	"net/mail"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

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
	value = strings.ToLower(strings.TrimSpace(value))
	parsed, err := mail.ParseAddress(value)
	if err != nil || parsed.Address != value || len(value) > 254 {
		f.Add(field, "must be an email address")
	}
	return value
}

func UUID(value string) bool {
	var id pgtype.UUID
	return len(value) == 36 && id.Scan(value) == nil
}
