package transform

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// -------------------------------------------------------
// CASE TRANSFORMS — handles (up), (low), (cap), (up, N)
// -------------------------------------------------------

// ApplyCaseTransforms finds all (up), (low), (cap) tags in the text
// and transforms the word(s) before them accordingly
func ApplyCaseTransforms(text string) string {
	// this pattern matches (up), (low), (cap) and optional number like (up, 3)
	re := regexp.MustCompile(`\((up|low|cap)(?:,\s*(\d+))?\)`)

	// keep looping until there are no more tags left in the text
	for re.MatchString(text) {
		loc := re.FindStringSubmatchIndex(text)
		if loc == nil {
			break
		}

		// get the command: "up", "low", or "cap"
		command := text[loc[2]:loc[3]]

		// default is 1 word, but if a number is given use that
		count := 1
		if loc[4] != -1 {
			n, err := strconv.Atoi(text[loc[4]:loc[5]])
			if err == nil {
				count = n
			}
		}

		// split text into: everything before the tag, and everything after
		before := text[:loc[0]]
		after := text[loc[1]:]

		// split the "before" text into individual words
		words := strings.Fields(before)
		if len(words) == 0 {
			// no words before the tag, just remove the tag
			text = strings.TrimRight(before, " ") + after
			continue
		}

		// find where to start applying the transformation
		start := len(words) - count
		if start < 0 {
			start = 0
		}

		// apply the case transformation to the last N words
		for i := start; i < len(words); i++ {
			words[i] = applyCase(words[i], command)
		}

		// rebuild the text without the tag
		text = strings.Join(words, " ") + after
	}

	return text
}

// applyCase applies uppercase, lowercase or capitalize to a single word
func applyCase(word, command string) string {
	switch command {
	case "up":
		// convert entire word to UPPERCASE
		return strings.ToUpper(word)
	case "low":
		// convert entire word to lowercase
		return strings.ToLower(word)
	case "cap":
		// Capitalize the first letter and normalize the remaining letters.
		if len(word) == 0 {
			return word
		}
		runes := []rune(strings.ToLower(word))
		runes[0] = unicode.ToUpper(runes[0])
		return string(runes)
	}
	return word
}

// -------------------------------------------------------
// NUMBER TRANSFORMS — handles (hex) and (bin)
// -------------------------------------------------------

// ApplyNumberTransforms converts hex and binary numbers to decimal
func ApplyNumberTransforms(text string) string {
	// first handle hex conversions
	text = applyNumberTransform(text, "hex", 16)
	// then handle binary conversions
	text = applyNumberTransform(text, "bin", 2)
	return text
}

// applyNumberTransform finds (tag) and converts the word before it
// from the given base to decimal
func applyNumberTransform(text, tag string, base int) string {
	// match a word followed by (hex) or (bin)
	pattern := fmt.Sprintf(`(\S+)\s+\(%s\)`, tag)
	re := regexp.MustCompile(pattern)

	return re.ReplaceAllStringFunc(text, func(match string) string {
		sub := re.FindStringSubmatch(match)
		if len(sub) < 2 {
			return match
		}
		// parse the number from its original base
		val, err := strconv.ParseInt(sub[1], base, 64)
		if err != nil {
			// if it fails to parse, leave it unchanged
			return match
		}
		// return the decimal version
		return fmt.Sprintf("%d", val)
	})
}

// -------------------------------------------------------
// PUNCTUATION FIXES — .,!?:; spacing rules
// -------------------------------------------------------

// FixPunctuation makes sure punctuation sticks to the word before it
// and has a space after it
func FixPunctuation(text string) string {
	// remove any double spaces first
	spaceRe := regexp.MustCompile(` +`)
	text = spaceRe.ReplaceAllString(text, " ")

	// handle grouped punctuation like ... or !? first
	// remove the space before them
	groupRe := regexp.MustCompile(` ([.!?]{2,})`)
	text = groupRe.ReplaceAllString(text, "$1")

	// remove space before single punctuation marks
	singleRe := regexp.MustCompile(` ([.,!?:;])`)
	text = singleRe.ReplaceAllString(text, "$1")

	// add a space after punctuation if followed directly by a letter or digit
	afterRe := regexp.MustCompile(`([.,!?:;])([^\s.,!?:;'"\n])`)
	text = afterRe.ReplaceAllString(text, "$1 $2")

	// clean up any double spaces again
	text = spaceRe.ReplaceAllString(text, " ")

	return text
}

// -------------------------------------------------------
// QUOTE FIXES — ' word ' becomes 'word'
// -------------------------------------------------------

// FixQuotes removes spaces between single quotes and the words inside them
func FixQuotes(text string) string {
	// Apostrophes within words (don't, I'm) are not quote delimiters.
	// Only trim complete quote pairs, leaving unmatched quotes untouched.
	runes := []rune(text)
	var out strings.Builder
	start := -1
	last := 0
	isWord := func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }
	for i, r := range runes {
		if r != '\'' {
			continue
		}
		previousWord := i > 0 && isWord(runes[i-1])
		nextWord := i+1 < len(runes) && isWord(runes[i+1])
		if previousWord && nextWord {
			continue
		}
		if start < 0 {
			// A trailing possessive apostrophe is not an opening quote.
			if previousWord {
				continue
			}
			start = i
			continue
		}
		out.WriteString(string(runes[last:start]))
		out.WriteRune('\'')
		out.WriteString(strings.TrimSpace(string(runes[start+1 : i])))
		out.WriteRune('\'')
		last = i + 1
		start = -1
	}
	out.WriteString(string(runes[last:]))
	return out.String()
}

// -------------------------------------------------------
// ARTICLE FIXES — "a" becomes "an" before vowels and h
// -------------------------------------------------------

// FixArticles replaces "a" with "an" when the next word
// starts with a vowel (a,e,i,o,u) or the letter h
func FixArticles(text string) string {
	// match standalone "a" or "A" before a word starting with vowel or h
	re := regexp.MustCompile(`\b([Aa])\s+([aeiouhAEIOUH]\w*)`)

	return re.ReplaceAllStringFunc(text, func(match string) string {
		sub := re.FindStringSubmatch(match)
		if len(sub) < 3 {
			return match
		}
		// preserve the original casing of the article
		if sub[1] == "A" {
			return "An " + sub[2]
		}
		return "an " + sub[2]
	})
}
