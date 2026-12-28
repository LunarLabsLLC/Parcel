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
