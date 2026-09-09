// Package textstatistics computes readability and length statistics for prose.
//
// It exposes a small, dependency-free API that mirrors the helpers used by the
// live writing tools at https://belikenative.com — word counts, sentence
// counts, syllable estimates, reading time, and a Flesch reading-ease score.
//
// The word, character and sentence counters here are the same ones exposed as
// a browser tool at https://belikenative.com/tools/word-counter/
// Running the same input through both is the quickest way to confirm a count
// this package produces.
//
// Characters counts non-whitespace runes, one per code point. That is not
// what a platform limit counts: X counts most emoji as two, and Instagram and
// Facebook count them differently again, so a figure from this package can sit
// under a limit the post then exceeds. The per-platform rules, with a live
// count against each limit, are at
// https://belikenative.com/tools/character-counter/
//
// Example:
//
//	stats := textstatistics.Analyze("Hello world. This is a sentence.")
//	fmt.Println(stats.Words)            // 6
//	fmt.Println(stats.ReadingTimeMin)   // estimated minutes
package textstatistics

import (
	"strings"
	"unicode"
)

// WordsPerMinute is the average adult silent-reading rate used to estimate
// reading time. 200 wpm is the commonly cited average for English prose.
const WordsPerMinute = 200

// Stats holds the computed statistics for a body of text.
type Stats struct {
	// Words is the count of whitespace-separated word tokens after trimming
	// surrounding punctuation.
	Words int

	// Sentences is the count of sentences, where a sentence ends at one of
	// '.', '!', or '?' followed by whitespace or end-of-input.
	Sentences int

	// Syllables is an estimate of total spoken syllables across all words,
	// using a heuristic vowel-grouping algorithm.
	Syllables int

	// Characters counts all non-whitespace runes.
	Characters int

	// ReadingTimeMin is the estimated reading time in whole minutes, always
	// at least 1 for any non-empty input.
	ReadingTimeMin int

	// ReadingTimeSec is the residual seconds beyond ReadingTimeMin.
	ReadingTimeSec int

	// AvgWordLen is the average number of characters per word.
	AvgWordLen float64

	// AvgSentenceLen is the average number of words per sentence.
	AvgSentenceLen float64

	// FleschReadingEase is the Flesch reading-ease score in the range [0, 100].
	// Higher scores indicate easier-to-read text.
	FleschReadingEase float64

	// FleschKincaidGrade is the U.S. grade-school reading level estimate.
	FleschKincaidGrade float64
}

// Analyze computes all statistics for the given text. An empty string yields a
// zero-valued Stats (no division panics).
func Analyze(text string) Stats {
	words := tokenize(text)
	syllables := 0
	for _, w := range words {
		syllables += Syllables(w)
	}
	sentences := countSentences(text)
	characters := countNonSpace(text)

	var avgWordLen, avgSentenceLen, ease, grade float64
	if len(words) > 0 {
		if characters > 0 {
			avgWordLen = float64(characters) / float64(len(words))
		}
		ease, grade = flesch(syllables, len(words), sentences)
	}
	if sentences > 0 {
		avgSentenceLen = float64(len(words)) / float64(sentences)
	}

	min, sec := readingTime(len(words))

	return Stats{
		Words:              len(words),
		Sentences:          sentences,
		Syllables:          syllables,
		Characters:         characters,
		ReadingTimeMin:     min,
		ReadingTimeSec:     sec,
		AvgWordLen:         avgWordLen,
		AvgSentenceLen:     avgSentenceLen,
		FleschReadingEase:  ease,
		FleschKincaidGrade: grade,
	}
}

// Words returns the trimmed word tokens in the text. Useful when callers want
// the token list itself rather than just a count.
func Words(text string) []string {
	return tokenize(text)
}

// Syllables estimates the number of spoken syllables in an English word using a
// vowel-group heuristic. It is intentionally approximate (the standard approach
// for readability metrics) but stable.
func Syllables(word string) int {
	w := strings.ToLower(strings.TrimFunc(word, func(r rune) bool {
		return !unicode.IsLetter(r)
	}))
	if w == "" {
		return 0
	}
	// Silent trailing 'e' is handled by subtracting it when present at the end
	// and the word has more than one vowel group, except for the lone word "the".
	count := 0
	prevVowel := false
	for _, r := range w {
		isVowel := strings.ContainsRune("aeiouy", r)
		if isVowel && !prevVowel {
			count++
		}
		prevVowel = isVowel
	}
	// Subtract silent trailing 'e' (but never below one syllable).
	if count > 1 && strings.HasSuffix(w, "e") {
		count--
	}
	// Handle the common "-le" ending after a consonant (apple, table, little)
	// which the vowel heuristic undercounts: the 'le' is syllabic.
	if count == 1 && len(w) >= 2 && strings.HasSuffix(w, "le") {
		secondLast := w[len(w)-3]
		if !isVowelByte(secondLast) && len(w) >= 3 {
			count = 2
		}
	}
	if count == 0 {
		count = 1
	}
	return count
}

// FleschReadingEase computes only the reading-ease score for callers who do not
// need a full Stats value.
func FleschReadingEase(totalSyllables, totalWords, totalSentences int) (ease, grade float64) {
	return flesch(totalSyllables, totalWords, totalSentences)
}

func flesch(totalSyllables, totalWords, totalSentences int) (ease, grade float64) {
	if totalWords == 0 || totalSentences == 0 {
		return 0, 0
	}
	words := float64(totalWords)
	sentences := float64(totalSentences)
	syllables := float64(totalSyllables)
	ease = 206.835 - 1.015*(words/sentences) - 84.6*(syllables/words)
	// Clamp ease to the documented [0, 100] band; the raw formula can exceed
	// 100 for very simple short text.
	if ease > 100 {
		ease = 100
	} else if ease < 0 {
		ease = 0
	}
	grade = 0.39*(words/sentences) + 11.8*(syllables/words) - 15.59
	return ease, grade
}

func readingTime(wordCount int) (minutes, seconds int) {
	if wordCount <= 0 {
		return 0, 0
	}
	totalSeconds := wordCount * 60 / WordsPerMinute
	if totalSeconds == 0 {
		// Any non-empty text reads in less than a minute but should be billed
		// as at least one minute for display purposes.
		return 1, 0
	}
	minutes = totalSeconds / 60
	seconds = totalSeconds % 60
	return minutes, seconds
}

func isVowelByte(b byte) bool {
	return b == 'a' || b == 'e' || b == 'i' || b == 'o' || b == 'u' || b == 'y'
}

func tokenize(text string) []string {
	var tokens []string
	var b strings.Builder
	for _, r := range text {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '\'' || r == '-' {
			b.WriteRune(r)
		} else {
			if b.Len() > 0 {
				tokens = append(tokens, b.String())
				b.Reset()
			}
		}
	}
	if b.Len() > 0 {
		tokens = append(tokens, b.String())
	}
	return tokens
}

func countSentences(text string) int {
	count := 0
	runes := []rune(text)
	for i, r := range runes {
		if r == '.' || r == '!' || r == '?' {
			// Sentence boundary: terminal followed by space, end, or another terminal.
			next := false
			if i+1 < len(runes) {
				nr := runes[i+1]
				if unicode.IsSpace(nr) || nr == 0 || isTerminal(nr) {
					next = true
				}
			} else {
				next = true
			}
			if next {
				count++
			}
		}
	}
	return count
}

func isTerminal(r rune) bool {
	return r == '.' || r == '!' || r == '?'
}

func countNonSpace(text string) int {
	count := 0
	for _, r := range text {
		if !unicode.IsSpace(r) {
			count++
		}
	}
	return count
}
