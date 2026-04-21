package shortcode

import "testing"

func TestGenerateUsesAllowedAlphabet(t *testing.T) {
	generator := NewRandomGenerator()
	code, err := generator.Generate()
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}

	if len(code) != Length {
		t.Fatalf("unexpected code length: %d", len(code))
	}

	for _, ch := range code {
		found := false
		for _, allowed := range Alphabet {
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
