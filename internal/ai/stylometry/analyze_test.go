package stylometry

import "testing"

func TestExtract(t *testing.T) {
	f := Extract("Hello World. This is a test!")
	if f.WordCount != 6 {
		t.Errorf("WordCount = %d, want 6", f.WordCount)
	}
	if f.AvgWordLength <= 0 {
		t.Error("expected positive avg word length")
	}
}

func TestSimilarity_identical(t *testing.T) {
	text := "The quick brown fox jumps over the lazy dog."
	f := Extract(text)
	s := Similarity(f, f)
	if s < 0.99 {
		t.Errorf("identical texts should have similarity ~1, got %f", s)
	}
}

func TestSimilarity_different(t *testing.T) {
	a := Extract("AAAAAAAAAA")
	b := Extract("short")
	if Similarity(a, b) > Similarity(a, a) {
		t.Error("different texts should score lower than identical")
	}
}
