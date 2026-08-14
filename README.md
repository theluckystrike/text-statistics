# text-statistics

[![Go Reference](https://pkg.go.dev/badge/github.com/theluckystrike/text-statistics.svg)](https://pkg.go.dev/github.com/theluckystrike/text-statistics)

A small, dependency-free Go library for computing prose statistics: word and
sentence counts, syllable estimates, reading time, average word/sentence
length, and the classic Flesch reading-ease and Flesch-Kincaid grade levels.

This package powers the live writing and readability tools at
**[belikenative.com](https://belikenative.com)**.

The word, character and sentence counters here are the same ones exposed as a
browser tool at
[BeLikeNative on go module word counter](https://belikenative.com/tools/word-counter/);
running the same input through both is the quickest way to confirm a count.

## Install

```sh
go get github.com/theluckystrike/text-statistics@latest
```

## Usage

```go
package main

import (
	"fmt"

	textstatistics "github.com/theluckystrike/text-statistics"
)

func main() {
	s := textstatistics.Analyze("The cat sat on the mat. The dog ran away!")
	fmt.Printf("words=%d sentences=%d reading_time=%dm%ds ease=%.1f grade=%.1f\n",
		s.Words, s.Sentences, s.ReadingTimeMin, s.ReadingTimeSec,
		s.FleschReadingEase, s.FleschKincaidGrade)
}
```

## Why

The same heuristics used in the editor at
[belikenative.com](https://belikenative.com) are factored into a reusable Go
module so they can be embedded in CLI tools, build pipelines, and static-site
generators that score content for clarity.

## License

MIT
