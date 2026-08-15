# Plan: UTF-8 String Reversal in Go

## Chosen Approach

Reverse by **Unicode code point (rune)**, not by byte and not by grapheme
cluster. Decode the string into `[]rune`, reverse that slice in place, and
convert back to `string`.

### Alternatives considered and rejected

- **Byte-level reversal (`for i := len(s)-1; i >= 0; i--`)**: This is the
  naive approach and is wrong for any non-ASCII input — it reverses the raw
  bytes of multi-byte UTF-8 sequences, producing invalid UTF-8 or garbage
  characters. Rejected because it fails the core requirement ("correctly").

- **Grapheme-cluster-level reversal (respecting combining marks, emoji ZWJ
  sequences, etc.)**: This is the "most correct" option from a human-text
  perspective (e.g. a string with combining diacritics or flag emoji would
  visually reverse correctly). It requires either a third-party library
  (e.g. `golang.org/x/text/unicode/norm` plus grapheme segmentation, or
  `github.com/rivo/uniseg`) since the Go standard library has no grapheme
  cluster segmentation. Rejected for this task: adds an external dependency
  and real complexity for a scope that only asks for "reverses a UTF-8
  string correctly" — the conventional reading of that phrase in Go
  exercises/interviews is "don't break multi-byte characters," i.e.
  rune-correctness, not full grapheme correctness.

- **Rune-level reversal (chosen)**: Uses only the standard library
  (`[]rune(s)`), is simple, well-understood, and fixes the actual bug the
  naive byte approach has. Accepted trade-off: combining character
  sequences and grapheme clusters spanning multiple runes (e.g. "é" as
  `e` + combining acute, or multi-rune emoji) will have their internal rune
  order reversed too, which can look wrong visually even though the output
  is still valid UTF-8.

## Architecture

Single-package, no external dependencies.

- **Component: `reverse` package (or a file in the target package)**
  - `ReverseString(s string) string` — the only public entry point.
    - State: none held across calls; purely functional, no shared/global
      state. All state (the rune slice being reversed) is local to the
      function call stack.
    - Interaction: called directly by test code and by any future caller;
      no I/O, no concurrency, no external services.

- **Component: test file `reverse_test.go`**
  - Table-driven tests calling `ReverseString` with a matrix of inputs
    (ASCII, multi-byte CJK, emoji, mixed, empty string, single rune) and
    asserting exact output equality.
  - Interaction: depends only on the `reverse` package's exported function.

That's the whole system: one pure function, one test file. No config, no
persistence, no network — state lives entirely on the stack of the single
function call.

## Trade-off Accepted

Rune-correctness, not grapheme-correctness. Strings containing combining
marks or multi-rune grapheme clusters (flags, skin-tone emoji modifiers,
ZWJ sequences) may reverse with visually incorrect internal ordering of
those clusters, even though byte-level validity is preserved.

**Revisit this if:** a concrete requirement emerges to correctly reverse
user-facing text containing combining diacritics or compound emoji (e.g.
this function is exposed in a user-facing text-editing feature). At that
point, pull in `github.com/rivo/uniseg` (or similar) and reverse grapheme
clusters instead of runes.

## Steps (ordered by dependency)

1. **Implement `ReverseString` using rune-slice reversal.**
   Standalone deliverable: a working, correct-for-the-chosen-scope function
   that compiles and can be manually verified. Nothing later depends on
   this being extended — if all further steps were abandoned, this alone
   is a usable, correct utility.

2. **Add table-driven unit tests covering ASCII, multi-byte, empty, and
   single-character cases.**
   Depends on step 1 existing (needs the function signature to test
   against). Standalone value: gives confidence the implementation is
   correct and documents expected behavior via examples. Can be abandoned
   after this point with a fully working, tested function.

3. **Add edge-case/regression tests: multi-rune grapheme clusters (combining
   marks, emoji ZWJ sequences) with explicit comments noting the accepted
   rune-level trade-off (i.e. asserting the *actual* rune-reversed output,
   not the "ideal" grapheme-reversed output).**
   Depends on step 2's test scaffolding. Standalone value: locks in and
   documents the current behavior/limitation so future changes are
   intentional, not accidental regressions. If abandoned here, the project
   still has a correct, well-tested function; only the documentation of
   the known limitation is missing.

4. **(Optional follow-up, out of current scope) Evaluate and prototype
   grapheme-cluster-aware reversal behind the same function name or a new
   `ReverseGraphemes` function.**
   Depends on step 3 having documented the gap it addresses. Entirely
   separable — can be dropped without affecting anything delivered above.

## Out of Scope (deliberately)

- Grapheme-cluster-aware reversal (see trade-off above) — not implemented,
  only flagged as a future revisit trigger.
- Locale-aware or bidirectional (RTL/BiDi) text reversal semantics.
- Performance optimization for very large strings (e.g. avoiding the
  `[]rune` allocation via streaming/two-pointer byte-decoding tricks) —
  the straightforward allocation-based approach is used; revisit only if
  profiling shows this matters.
- CLI wrapper, package/module publishing, benchmarking harness — this is
  scoped to the function and its tests only.
