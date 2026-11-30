package opennox

import (
	"bytes"
	"io"
	"math/rand/v2"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/opennox/libs/ifs"
)

var westwoodWordFilter = sync.OnceValue(loadWestwoodWordFilter)

func loadWestwoodWordFilter() *regexp.Regexp {
	defaultWords := []string{"asshole", "bitch", "cunt", "damn", "fuck", "fucking", "motherfucker", "shit", "bullshit"}
	f, err := ifs.Open("nl.cfg")
	if err == nil {
		defer f.Close()
		if data, err := io.ReadAll(io.LimitReader(f, 64*1024)); err == nil {
			if words := decodeWestwoodWords(data); len(words) != 0 {
				defaultWords = words
			}
		}
	}
	slices.SortStableFunc(defaultWords, func(a, b string) int { return len(b) - len(a) })
	for i := range defaultWords {
		defaultWords[i] = regexp.QuoteMeta(defaultWords[i])
	}
	return regexp.MustCompile(`(?i)\b(?:` + strings.Join(defaultWords, "|") + `)\b`)
}

func decodeWestwoodWords(data []byte) []string {
	// WOLAPI.dll 2100E4E0 reads NL.CFG line by line, subtracting ten
	// from each byte. Spaces distinguish phrases from individual words.
	var words []string
	for line := range bytes.SplitSeq(data, []byte{'\n'}) {
		line = bytes.TrimSuffix(line, []byte{'\r'})
		if len(line) == 0 || len(line) > 69 {
			continue
		}
		decoded := make([]byte, len(line))
		for i, b := range line {
			decoded[i] = b - 10
		}
		word := string(bytes.TrimSpace(decoded))
		if word != "" && strings.IndexFunc(word, func(r rune) bool { return r < ' ' || r > '~' }) == -1 {
			words = append(words, word)
		}
	}
	return words
}

func filterWestwoodChat(text string) string {
	return westwoodWordFilter().ReplaceAllStringFunc(text, func(word string) string {
		const symbols = "!@#$%&*?"
		var masked strings.Builder
		masked.Grow(len(word))
		for range word {
			masked.WriteByte(symbols[rand.IntN(len(symbols))])
		}
		return masked.String()
	})
}
