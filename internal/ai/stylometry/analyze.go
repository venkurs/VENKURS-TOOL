// Package stylometry — authorship / stylometric analysis
// Spec: §3 Stylistic analysis
package stylometry

import (
	"strings"
	"unicode"
)

// Features extracted from text for stylometric comparison.
type Features struct {
	WordCount      int     `json:"word_count"`
	AvgWordLength  float64 `json:"avg_word_length"`
	UppercaseRatio float64 `json:"uppercase_ratio"`
	PunctRatio     float64 `json:"punct_ratio"`
}

// Extract computes basic stylometric features.
func Extract(text string) Features {
	words := strings.Fields(text)
	if len(words) == 0 {
		return Features{}
	}
	var totalLen, upper, punct int
	for _, w := range words {
		totalLen += len(w)
		for _, r := range w {
			if unicode.IsUpper(r) {
				upper++
			}
			if unicode.IsPunct(r) {
				punct++
			}
		}
	}
	chars := len([]rune(text))
	if chars == 0 {
		chars = 1
	}
	return Features{
		WordCount:      len(words),
		AvgWordLength:  float64(totalLen) / float64(len(words)),
		UppercaseRatio: float64(upper) / float64(chars),
		PunctRatio:     float64(punct) / float64(chars),
	}
}

// Similarity returns cosine-like similarity between feature vectors (stub).
func Similarity(a, b Features) float64 {
	if a.WordCount == 0 || b.WordCount == 0 {
		return 0
	}
	diff := abs(a.AvgWordLength-b.AvgWordLength) + abs(a.UppercaseRatio-b.UppercaseRatio)
	return max(0, 1.0-diff)
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}

func max(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}
