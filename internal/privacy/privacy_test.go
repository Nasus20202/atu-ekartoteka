package privacy

import "testing"

func TestPlaceholders(t *testing.T) {
	if Placeholder("nazwa administratora") != "[[nazwa administratora]]" {
		t.Error("Placeholder")
	}
	if CountPlaceholders("a [[x]] b [[y z]] c") != 2 || CountPlaceholders("[[x]][[y]]") != 2 ||
		CountPlaceholders("zwykły tekst [link](https://x.pl)") != 0 || CountPlaceholders("") != 0 {
		t.Error("CountPlaceholders")
	}
	if !HasPlaceholder("x [[y]]") || HasPlaceholder("x [y]") {
		t.Error("HasPlaceholder")
	}
}
