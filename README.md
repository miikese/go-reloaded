# Go Reloaded

A small Go command-line text transformation exercise. Reads a text file, applies the exercise's editing rules and writes the result to another file. Uses the Go standard library only.

## Run locally

Requires Go 1.22.2 or newer.

```sh
go run . sample.txt /tmp/go-reloaded-result.txt
cat /tmp/go-reloaded-result.txt
```

Choose a separate output path: the program replaces any existing output file. No personal data is uploaded and no web server is required.

## Supported transformations

- `(up)`, `(low)` and `(cap)` edit the preceding word. A count such as `(up, 3)` edits that many preceding words. Capitalization uppercases the first letter and lowercases the rest, including Unicode text.
- `(hex)` and `(bin)` convert the preceding valid signed 64-bit integer to decimal. Invalid or overflowing numbers remain unchanged.
- Punctuation attaches to the preceding word and receives a following space when needed.
- Complete pairs of single quotes hug their contents; ordinary contractions and trailing possessive apostrophes are preserved. Unmatched quotes remain unchanged.
- `a` becomes `an` before a vowel or `h`, following the exercise's simplified rule; this is not a general English grammar checker.

This implementation processes case directives, number directives, punctuation, quotes and articles in that order. It is intended for prose exercises, not lossless formatting or arbitrarily interleaved conversion directives: case directives may normalize earlier whitespace, and the output ends with a newline.

## Checks

```sh
go test ./...
go vet ./...
```

Regression tests cover the existing transformations, mixed-case capitalization and quote spacing beside contractions, possessives, Unicode and unmatched delimiters.
