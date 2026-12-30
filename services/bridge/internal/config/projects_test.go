package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInvalidProjects(t *testing.T) {
	const valid = `{"version":1,"machineId":"local","roots":[{"path":"/example","projects":[{"path":"app","label":"Review"}]}]}`
	file := filepath.Join(t.TempDir(), "config.json")
	for _, bad := range []string{
		valid + "{}", valid + strings.Repeat(" ", 65536), "null",
		strings.Replace(valid, "version", "other", 1), strings.Replace(valid, ":1", ":2", 1),
		strings.Replace(valid, "local", "machine/path", 1), strings.Replace(valid, "/example", "relative", 1),
		strings.Replace(valid, "app", "../app", 1), strings.Replace(valid, "app", "/outside", 1),
		strings.Replace(valid, "Review", "a/b", 1), strings.Replace(valid, "Review", `a\nb`, 1),
		strings.Replace(valid, "Review", strings.Repeat("x", 81), 1),
	} {
		if err := os.WriteFile(file, []byte(bad), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := LoadProjects(file); err != ErrInvalid {
			t.Fatal("accepted invalid config")
		}
	}
}
