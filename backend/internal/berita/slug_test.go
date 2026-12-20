package berita

import (
	"strings"
	"testing"
)

func TestSlugify(t *testing.T) {
	cases := map[string]string{
		"Café Über  Größe":         "cafe-uber-groe",
		"  --Halo,   Dunia!-- ":    "halo-dunia",
		"!!!":                      fallbackSlug,
		strings.Repeat("a b ", 50): strings.TrimRight(strings.Repeat("a-b-", 20), "-"),
	}
	for in, want := range cases {
		if got := Slugify(in); got != want {
			t.Errorf("Slugify(%q) = %q, want %q", in, got, want)
		}
	}
}
