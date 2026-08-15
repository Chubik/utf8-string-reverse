# Brainstorm: Reverse a UTF-8 String in Go

## What the user actually needs

A Go function that takes a string and returns it reversed, where "reversed"
is defined at the level a human reading the text would expect — not at the
level of raw bytes. Go strings are UTF-8 byte sequences, and a naive
byte-reversal breaks any string containing multi-byte characters (accented
letters, CJK text, emoji, etc.) by producing invalid UTF-8 or scrambled
glyphs. The user wants correctness for the general case of "text", plus
tests that prove it, presumably as a small reusable utility (function +
test file), not a CLI or service.

## Who it is for

A Go developer (possibly this same user in a later task) who needs a
reliable string-reversal helper — likely for a coding exercise, interview
prep, or as a small library function in a larger codebase. No indication of
performance-critical/production-scale requirements; correctness and
clarity matter more than raw speed.

## What already exists that could be reused

- The project directory is essentially empty (just a README and git
  scaffolding) — no existing Go module, no existing string utilities.
- Go's standard library has no built-in string-reverse function (this is a
  known, deliberate gap — reversing "correctly" depends on what unit you
  reverse by: bytes, runes, or grapheme clusters, and stdlib doesn't
  presume for you).
- `unicode/utf8` provides rune-decoding primitives (`DecodeRuneInString`,
  `RuneCountInString`) that are the standard building blocks for a
  rune-safe reversal.
- `golang.org/x/text/unicode/norm` or third-party grapheme-cluster
  libraries (e.g. `github.com/rivo/uniseg`) exist for reversing by
  user-perceived character (grapheme cluster) rather than by rune — needed
  only if combining marks / emoji-with-modifiers must stay visually intact.
- Common well-known reference implementations (e.g. the classic "reverse a
  string in Go" blog posts) all converge on: convert to `[]rune`, swap
  ends, convert back. That's the de facto community-standard baseline.

## Smallest useful version

A single function `func ReverseString(s string) string` that:
- Decodes the input into runes (via `[]rune(s)` or manual UTF-8 decoding).
- Reverses the rune order.
- Reassembles into a string.

Paired with a test file using table-driven tests covering: empty string,
ASCII, accented/multi-byte characters, mixed-width text, and at least one
edge case (e.g. a string with combining diacritical marks) documented as a
known limitation if not handled. This is buildable with only the standard
library, no new dependencies, no module changes beyond `go mod init` if
needed.

## Approaches worth considering

### 1. Byte-reversal (naive, for baseline/contrast only)
Reverse the raw `[]byte` of the string.
- **Cost:** Trivial, one line.
- **Breaks down:** Corrupts any multi-byte UTF-8 sequence — produces
  invalid UTF-8 or mojibake for any non-ASCII input. Not actually a
  candidate for the "correct" solution; worth mentioning only as the
  counter-example that motivates the real approaches, and possibly as a
  negative test case.

### 2. Rune-based reversal ([]rune conversion)
Convert string to `[]rune`, reverse the slice, convert back to string.
- **Cost:** One extra allocation for the rune slice; O(n) time and space.
  Very simple to write and read.
- **Breaks down:** Does not preserve user-perceived characters when a
  "character" is composed of multiple runes — e.g. combining diacritics
  (e.g. `e` + U+0301 combining acute accent), or emoji built from multiple
  code points joined by ZWJ (zero-width joiner) or modified by
  variation/skin-tone selectors. Reversing rune-by-rune will detach a
  combining mark from its base character and reattach it to the wrong
  neighbor, or split an emoji sequence into garbage. For most "reverse
  this string" tasks (interview-style, general text) this is considered
  the correct and expected solution.

### 3. Manual UTF-8 decoding with `unicode/utf8`
Walk the byte string with `utf8.DecodeRuneInString`, collect runes (or
directly their byte spans) from the end, build result without relying on
the `[]rune` conversion built into the language.
- **Cost:** More code, more explicit, marginally more control over
  behavior for malformed input (`utf8.RuneError` handling).
- **Breaks down:** Functionally equivalent to approach 2 in terms of
  output; it's a lower-level way to do the same rune-level reversal, worth
  it only if we need custom error handling for invalid UTF-8 sequences
  (e.g. deciding whether to drop, replace, or preserve invalid bytes
  as-is), or want to avoid the `[]rune` allocation by reversing byte spans
  in place.

### 4. Grapheme-cluster-aware reversal (third-party library)
Use a library like `github.com/rivo/uniseg` (implements Unicode Text
Segmentation, UAX #29) to split the string into grapheme clusters, reverse
those, and reassemble.
- **Cost:** External dependency, more complexity, slightly more code, and
  goes beyond what "reverses a UTF-8 string" typically means in casual
  usage.
- **Breaks down:** This is the only approach that correctly handles
  combining marks and complex emoji as atomic units — but it's likely
  over-engineering unless the task explicitly cares about grapheme
  correctness (flag emoji, skin-tone modifiers, Zalgo text). Adds a
  dependency to what's presumably meant to be a small self-contained
  exercise.

## Open questions

1. Does "correctly" mean rune-level correctness (valid UTF-8, code points
   in the right order) or full grapheme-cluster (user-perceived character)
   correctness? This determines whether approach 2/3 suffices or approach
   4 is required.
2. Is a third-party dependency (e.g. `uniseg`) acceptable, or should the
   solution be standard-library-only?
3. What should happen on invalid/malformed UTF-8 input — error out, pass
   through unchanged, replace with U+FFFD, or is this out of scope?
4. Is there an existing Go module in this repo (go.mod) to fit into, or do
   we need to initialize one from scratch, and does it dictate a package
   name/location?
5. Are there performance or size constraints (e.g. very large strings,
   avoiding allocations) or is this purely a correctness/readability
   exercise?
6. What test format is expected — plain `testing` table-driven tests, or
   is a specific testing style/framework already used elsewhere in this
   user's projects?
