package shortcode

import "testing"

func TestGenerateFromURLDeterministic(t *testing.T) {
	code1 := GenerateFromURL("https://example.com", 0)
	code2 := GenerateFromURL("https://example.com", 0)

	if code1 != code2 {
		t.Fatalf("expected deterministic code, got %q and %q", code1, code2)
	}
}

func TestGenerateFromURLChangesWithProbe(t *testing.T) {
	base := GenerateFromURL("https://example.com", 0)
	probe := GenerateFromURL("https://example.com", 4)

	if base == probe {
		t.Fatalf("expected different code for different probe values")
	}
}

func TestGenerateFromURLUsesAllowedAlphabet(t *testing.T) {
	code := GenerateFromURL("https://example.com", 0)

	if len(code) != length {
		t.Fatalf("unexpected code length: %d", len(code))
	}

	for _, ch := range code {
		found := false
		for _, allowed := range alphabet {
			if ch == allowed {
				found = true
				break
			}
		}

		if !found {
			t.Fatalf("unexpected character in code: %q", ch)
		}
	}
}
