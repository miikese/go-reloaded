package transform

import "testing"

// -------------------------------------------------------
// CASE TRANSFORM TESTS
// -------------------------------------------------------

// test that (up) converts one word to uppercase
func TestApplyUp(t *testing.T) {
	result := ApplyCaseTransforms("Ready, set, go (up) !")
	expected := "Ready, set, GO !"
	if result != expected {
		t.Errorf("got %q, expected %q", result, expected)
	}
}

// test that (low) converts one word to lowercase
func TestApplyLow(t *testing.T) {
	result := ApplyCaseTransforms("I should stop SHOUTING (low)")
	expected := "I should stop shouting"
	if result != expected {
		t.Errorf("got %q, expected %q", result, expected)
	}
}

// test that (cap) capitalizes the first letter of a word
func TestApplyCap(t *testing.T) {
	result := ApplyCaseTransforms("Welcome to the Brooklyn bridge (cap)")
	expected := "Welcome to the Brooklyn Bridge"
	if result != expected {
		t.Errorf("got %q, expected %q", result, expected)
	}
}

// test that (up, 2) converts the last 2 words to uppercase
func TestUpWithNumber(t *testing.T) {
	result := ApplyCaseTransforms("This is so exciting (up, 2)")
	expected := "This is SO EXCITING"
	if result != expected {
		t.Errorf("got %q, expected %q", result, expected)
	}
}

// test that (low, 3) converts the last 3 words to lowercase
func TestLowWithNumber(t *testing.T) {
	result := ApplyCaseTransforms("IT WAS THE (low, 3) winter of despair")
	expected := "it was the winter of despair"
	if result != expected {
		t.Errorf("got %q, expected %q", result, expected)
	}
}

// test that (cap, 6) capitalizes the last 6 words
func TestCapWithNumber(t *testing.T) {
	result := ApplyCaseTransforms("it was the age of foolishness (cap, 6)")
	expected := "It Was The Age Of Foolishness"
	if result != expected {
		t.Errorf("got %q, expected %q", result, expected)
	}
}

// -------------------------------------------------------
// NUMBER TRANSFORM TESTS
// -------------------------------------------------------

// test hex to decimal conversion
func TestHex(t *testing.T) {
	result := ApplyNumberTransforms("1E (hex) files were added")
	expected := "30 files were added"
	if result != expected {
		t.Errorf("got %q, expected %q", result, expected)
	}
}

// test binary to decimal conversion
func TestBin(t *testing.T) {
	result := ApplyNumberTransforms("It has been 10 (bin) years")
	expected := "It has been 2 years"
	if result != expected {
		t.Errorf("got %q, expected %q", result, expected)
	}
}

// -------------------------------------------------------
// PUNCTUATION TESTS
// -------------------------------------------------------

// test that punctuation sticks to the previous word
func TestPunctuation(t *testing.T) {
	result := FixPunctuation("I was sitting over there ,and then BAMM !!")
	expected := "I was sitting over there, and then BAMM!!"
	if result != expected {
		t.Errorf("got %q, expected %q", result, expected)
	}
}

// test that ... stays together and attaches to previous word
func TestEllipsis(t *testing.T) {
	result := FixPunctuation("I was thinking ... You were right")
	expected := "I was thinking... You were right"
	if result != expected {
		t.Errorf("got %q, expected %q", result, expected)
	}
}

// -------------------------------------------------------
// QUOTE TESTS
// -------------------------------------------------------

// test that single quotes hug one word
func TestQuotesSingleWord(t *testing.T) {
	result := FixQuotes("I am exactly how they describe me: ' awesome '")
	expected := "I am exactly how they describe me: 'awesome'"
	if result != expected {
		t.Errorf("got %q, expected %q", result, expected)
	}
}

// test that single quotes hug multiple words
func TestQuotesMultipleWords(t *testing.T) {
	result := FixQuotes("As Elton John said: ' I am the most well-known homosexual in the world '")
	expected := "As Elton John said: 'I am the most well-known homosexual in the world'"
	if result != expected {
		t.Errorf("got %q, expected %q", result, expected)
	}
}

// -------------------------------------------------------
// ARTICLE TESTS
// -------------------------------------------------------

// test that lowercase "a" becomes "an" before a vowel
func TestArticleLowercase(t *testing.T) {
	result := FixArticles("There it was. a amazing rock!")
	expected := "There it was. an amazing rock!"
	if result != expected {
		t.Errorf("got %q, expected %q", result, expected)
	}
}

// test that uppercase "A" becomes "An" before a vowel
func TestArticleUppercase(t *testing.T) {
	result := FixArticles("There it was. A amazing rock!")
	expected := "There it was. An amazing rock!"
	if result != expected {
		t.Errorf("got %q, expected %q", result, expected)
	}
}

// test that "a" becomes "an" before a word starting with h
func TestArticleBeforeH(t *testing.T) {
	result := FixArticles("It was a honest mistake")
	expected := "It was an honest mistake"
	if result != expected {
		t.Errorf("got %q, expected %q", result, expected)
	}
}

func TestCapNormalizesRemainingLetters(t *testing.T) {
	for _, test := range []struct{ input, want string }{
		{"hELLo (cap)", "Hello"},
		{"éCOLE (cap)", "École"},
		{"mIXED cASE (cap, 2)", "Mixed Case"},
	} {
		if got := ApplyCaseTransforms(test.input); got != test.want {
			t.Errorf("ApplyCaseTransforms(%q) = %q, want %q", test.input, got, test.want)
		}
	}
}

func TestQuoteSpacingAndApostrophes(t *testing.T) {
	for _, test := range []struct{ input, want string }{
		{"'hello '", "'hello'"},
		{"' hello'", "'hello'"},
		{"' hello ' and ' world '", "'hello' and 'world'"},
		{"don't say ' hello '", "don't say 'hello'"},
		{"I'm reading ' it's useful '", "I'm reading 'it's useful'"},
		{"students' books and ' notes '", "students' books and 'notes'"},
		{"an unmatched ' quote", "an unmatched ' quote"},
		{"'\tÉcole\t'", "'École'"},
	} {
		if got := FixQuotes(test.input); got != test.want {
			t.Errorf("FixQuotes(%q) = %q, want %q", test.input, got, test.want)
		}
	}
}
