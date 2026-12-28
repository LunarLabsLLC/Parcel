package validate

import (
	"strings"
	"testing"
)

func TestUUID(t *testing.T) {
	t.Parallel()
	const id = "0198c0de-0000-7000-8000-00000000000a"
	for value, want := range map[string]bool{
		id: true, strings.ToUpper(id): true, "": false, strings.ReplaceAll(id, "-", ""): false, "{" + id + "}": false, "urn:uuid:" + id: false,
		strings.Replace(id, "-", "x", 1): false, id[:35]: false, id[:35] + "g": false, id[:35] + "\x00": false,
	} {
		if got := UUID(value); got != want {
			t.Errorf("UUID(%q) = %v", value, got)
		}
	}
}

func TestEmail(t *testing.T) {
	t.Parallel()
	for given, want := range map[string]string{
		" Mira@Example.TEST ": "mira@example.test", "mira+tag@example.test": "mira+tag@example.test", "\u017Dofie@p\u0159\u00EDklad.test": "\u017Eofie@p\u0159\u00EDklad.test",
		"m\u0131ra@example.test": "m\u0131ra@example.test", "\u043Cira@example.test": "\u043Cira@example.test",
		"mi\u212Ae@example.test": "", "\uFF4Dike@example.test": "", "mike\uFF20example.test": "", "mike@ex\u017Fample.test": "", "m\u0130ke@example.test": "",
		"mi\u00ADke@example.test": "", "mi\u200Bke@example.test": "", "mike\u200D@example.test": "", "mike@\u202Eexample.test": "", "mike@example.test\uFEFF": "",
		"mi\uFE0Fke@example.test": "", "mi\u034Fke@example.test": "", "mi\u115Fke@example.test": "", "mi\U000E0100ke@example.test": "", "mi\u0085ke@example.test": "", "mi\u2028ke@example.test": "", "mi\u1680ke@example.test": "", "mi\uE000ke@example.test": "",
		"mi\u2800ke@example.test": "", "mi\U0001D159ke@example.test": "", "mi\U00016FE4ke@example.test": "", "mi\U00013441ke@example.test": "", "mi\U00013442ke@example.test": "",
		"\u0928\u093F\u092F\u092E@example.test": "\u0928\u093F\u092F\u092E@example.test",
		"\uFB01n@example.test":                  "", "e\u0301mile@example.test": "", "mira": "", "Mira <mira@example.test>": "", "mira@example.test, x@example.test": "",
		strings.Repeat("m", 250) + "@example.test": "",
	} {
		var fields Fields
		got := fields.Email("email", given)
		if refused := fields.Err() != nil; refused != (want == "") || !refused && got != want {
			t.Errorf("Email(%+q) = %+q, refused %v, want %+q", given, got, refused, want)
		}
	}
}
