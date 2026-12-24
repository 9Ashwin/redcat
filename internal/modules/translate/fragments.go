package translate

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
)

type fragment struct {
	text   string
	suffix string
	plain  bool
}

// paragraphSeparator mirrors the thinking-translation plugin: paragraphs are
// separated by one or more blank lines, and the exact separator is retained
// as a suffix so reassembly preserves the original whitespace.
var paragraphSeparator = regexp.MustCompile(`\r?\n(?:[\t ]*\r?\n)+`)

func fragments(text string, maxTextChars int) []fragment {
	if maxTextChars < 2 {
		maxTextChars = DefaultMaxTextChars
	}
	out := make([]fragment, 0, 8)
	separators := paragraphSeparator.FindAllStringIndex(text, -1)
	start := 0
	for _, sep := range separators {
		appendParagraph(&out, text[start:sep[0]], text[sep[0]:sep[1]], maxTextChars)
		start = sep[1]
	}
	appendParagraph(&out, text[start:], "", maxTextChars)
	return out
}

func appendParagraph(out *[]fragment, paragraph, suffix string, maxTextChars int) {
	if utf16Length(paragraph) <= maxTextChars {
		*out = append(*out, fragment{text: paragraph, suffix: suffix, plain: strings.TrimSpace(paragraph) == ""})
		return
	}
	remaining := paragraph
	for utf16Length(remaining) > maxTextChars {
		cut := cutUTF16Prefix(remaining, maxTextChars)
		if cut <= 0 {
			cut = maxTextChars
		}
		chunk := remaining[:cut]
		cut = preferWordBoundary(chunk, cut)
		source := remaining[:cut]
		remaining = remaining[cut:]
		space := leadingWhitespace(remaining)
		*out = append(*out, fragment{text: source, suffix: space, plain: strings.TrimSpace(source) == ""})
		remaining = remaining[len(space):]
	}
	*out = append(*out, fragment{text: remaining, suffix: suffix, plain: strings.TrimSpace(remaining) == ""})
}

func utf16Length(text string) int {
	total := 0
	for _, r := range text {
		if size := utf16.RuneLen(r); size > 0 {
			total += size
		} else {
			total++
		}
	}
	return total
}

// cutUTF16Prefix returns the longest byte prefix whose UTF-16 length is at
// most max. It never splits a surrogate pair.
func cutUTF16Prefix(text string, max int) int {
	units := 0
	for i := 0; i < len(text); {
		r, size := utf8.DecodeRuneInString(text[i:])
		runits := utf16.RuneLen(r)
		if runits < 1 {
			runits = 1
		}
		if units+runits > max {
			return i
		}
		units += runits
		i += size
	}
	return len(text)
}

// preferWordBoundary backs the cut up to the start of the last whitespace run
// so long paragraphs split between words when possible.
func preferWordBoundary(chunk string, cut int) int {
	i := len(chunk)
	for i > 0 {
		r, size := utf8.DecodeLastRuneInString(chunk[:i])
		if unicode.IsSpace(r) {
			break
		}
		i -= size
	}
	if i == 0 {
		return cut
	}
	start := i
	for start > 0 {
		r, size := utf8.DecodeLastRuneInString(chunk[:start])
		if !unicode.IsSpace(r) {
			break
		}
		start -= size
	}
	if start == 0 {
		return cut
	}
	return start
}

func leadingWhitespace(text string) string {
	i := 0
	for i < len(text) {
		r, size := utf8.DecodeRuneInString(text[i:])
		if !unicode.IsSpace(r) {
			break
		}
		i += size
	}
	return text[:i]
}

func trimOuterWhitespace(text string) (prefix, core, suffix string) {
	start := 0
	for start < len(text) {
		r, size := utf8.DecodeRuneInString(text[start:])
		if !unicode.IsSpace(r) {
			break
		}
		start += size
	}
	end := len(text)
	for end > start {
		r, size := utf8.DecodeLastRuneInString(text[:end])
		if !unicode.IsSpace(r) {
			break
		}
		end -= size
	}
	return text[:start], text[start:end], text[end:]
}
