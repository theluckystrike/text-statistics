package textstatistics

import (
	"math"
	"testing"
)

func approxEqual(a, b, tol float64) bool {
	return math.Abs(a-b) < tol
}

func TestAnalyzeBasic(t *testing.T) {
	s := Analyze("The cat sat on the mat. The dog ran away!")
	if s.Words != 10 {
		t.Errorf("Words = %d, want 10", s.Words)
	}
	if s.Sentences != 2 {
		t.Errorf("Sentences = %d, want 2", s.Sentences)
	}
	if s.Characters == 0 {
		t.Error("Characters should be > 0 for non-empty input")
	}
}

func TestAnalyzeEmpty(t *testing.T) {
	s := Analyze("")
	if s.Words != 0 || s.Sentences != 0 || s.ReadingTimeMin != 0 {
		t.Errorf("empty input should give zero Stats, got %+v", s)
	}
}

func TestReadingTime(t *testing.T) {
	// 200 wpm => 400 words => exactly 2 minutes.
	tokens := make([]string, 400)
	for i := range tokens {
		tokens[i] = "word"
	}
	s := Analyze(join(tokens, " "))
	if s.ReadingTimeMin != 2 {
		t.Errorf("ReadingTimeMin = %d, want 2", s.ReadingTimeMin)
	}
	if s.ReadingTimeSec != 0 {
		t.Errorf("ReadingTimeSec = %d, want 0", s.ReadingTimeSec)
	}
}

func TestReadingTimeFloor(t *testing.T) {
	// Any non-empty short text should be at least 1 minute.
	s := Analyze("hi")
	if s.ReadingTimeMin < 1 {
		t.Errorf("ReadingTimeMin = %d, want >= 1", s.ReadingTimeMin)
	}
}

func TestSyllables(t *testing.T) {
	cases := map[string]int{
		"":          0,
		"a":         1,
		"the":       1,
		"cat":       1,
		"running":   2,
		"because":   2,
		"beautiful": 3, // beau-ti-ful -> 3 vowel groups, no silent e
		"apple":     2,
		"cake":      1, // silent trailing e
	}
	for word, want := range cases {
		got := Syllables(word)
		if got != want {
			t.Errorf("Syllables(%q) = %d, want %d", word, got, want)
		}
	}
}

func TestFleschScoresInRange(t *testing.T) {
	s := Analyze("The cat sat on the mat. The dog ran away quickly. Birds sang in the bright morning sun.")
	if s.FleschReadingEase < 0 || s.FleschReadingEase > 100 {
		t.Errorf("FleschReadingEase out of [0,100]: %f", s.FleschReadingEase)
	}
	// Simple short words should produce a high ease score (>70).
	if s.FleschReadingEase < 70 {
		t.Errorf("expected high ease for simple text, got %f", s.FleschReadingEase)
	}
}

func TestFleschReadingEaseFunc(t *testing.T) {
	ease, grade := FleschReadingEase(30, 20, 2)
	// Sanity: ease should be plausible and grade a finite number.
	if math.IsNaN(ease) || math.IsNaN(grade) {
		t.Fatal("Flesch scores are NaN")
	}
	if !approxEqual(ease, 206.835-1.015*10-84.6*1.5, 0.01) {
		t.Errorf("ease = %f, unexpected", ease)
	}
}

func TestFleschReadingEaseZero(t *testing.T) {
	ease, grade := FleschReadingEase(0, 0, 0)
	if ease != 0 || grade != 0 {
		t.Errorf("zero input should give (0,0), got (%f,%f)", ease, grade)
	}
}

func TestAvgWordLen(t *testing.T) {
	s := Analyze("aa bb cc")
	// Each word is 2 chars => avg 2.0
	if !approxEqual(s.AvgWordLen, 2.0, 1e-9) {
		t.Errorf("AvgWordLen = %f, want 2.0", s.AvgWordLen)
	}
}

func TestAvgSentenceLen(t *testing.T) {
	s := Analyze("one two three. four five.")
	if !approxEqual(s.AvgSentenceLen, 2.5, 1e-9) {
		t.Errorf("AvgSentenceLen = %f, want 2.5", s.AvgSentenceLen)
	}
}

func TestWords(t *testing.T) {
	w := Words("Hello, world!")
	if len(w) != 2 || w[0] != "Hello" || w[1] != "world" {
		t.Errorf("Words = %v, want [Hello world]", w)
	}
}

// join is a tiny helper to avoid importing strings in test noise.
func join(parts []string, sep string) string {
	out := ""
	for i, p := range parts {
		if i > 0 {
			out += sep
		}
		out += p
	}
	return out
}
