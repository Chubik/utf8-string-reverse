# Spec: UTF-8 String Reversal in Go

Implements the approach chosen in `docs/specs/plan.md`: reverse by Unicode
code point (rune), standard library only, no external dependencies.

## 0. Prerequisite: Go module

No `go.mod` exists in this repository yet. Before writing code:

```
go mod init reverse
```

(module name `reverse` — if this conflicts with an existing import path
convention in a parent workspace, use `example.com/reverse` instead; either
is acceptable, but the module name MUST match the package import path used
in test files' import statements, if any).

If a `go.mod` already exists at the time of implementation, do not
overwrite it — add the new package under it instead, adjusting the file
paths below to match.

## 1. Component: `ReverseString` function

- **Responsibility:** Given a Go `string`, return a new `string` containing
  the same Unicode code points (runes) in reverse order. Does not reverse
  bytes and does not reverse grapheme clusters (see plan.md trade-off).
- **File:** `reverse.go` (package `reverse`, at module root)

### Signature

```go
package reverse

func ReverseString(s string) string
```

### Inputs

| Name | Type     | Optional | Notes |
|------|----------|----------|-------|
| `s`  | `string` | no       | Any Go string, including empty string and strings containing invalid UTF-8 byte sequences. There is no way to pass "no value"; the zero value of `string` is `""` and MUST be handled as a normal input (see 1.3). |

### Output

| Type     | Notes |
|----------|-------|
| `string` | The rune-reversed string. Never an error; the function has no error return. Output length in bytes may differ from input length in bytes ONLY when the input contains invalid UTF-8 (see 1.3); for valid UTF-8 input, output byte length always equals input byte length. |

### 1.1 Algorithm (must match exactly)

1. Convert `s` to `[]rune` via `r := []rune(s)`.
2. Reverse `r` in place using a two-pointer swap: for `i := 0; i < len(r)/2; i++`, swap `r[i]` and `r[len(r)-1-i]`.
3. Return `string(r)`.

This is the entire implementation. Do not use `unicode/utf8` manual
decoding, do not use reflection, do not use any import beyond none (the
function requires zero imports).

### 1.2 Behavior on valid UTF-8 input

- Given `s` composed entirely of valid UTF-8 runes, `ReverseString(s)`
  returns a string with those runes in reverse order, and
  `ReverseString(ReverseString(s)) == s` holds for all such `s`.
- Empty string input (`s == ""`) returns `""`.
- Single-rune input returns the same string unchanged (a single rune
  reversed is itself).

### 1.3 Error case: invalid UTF-8 input

Go's `[]rune(s)` conversion does not error on invalid UTF-8; each invalid
byte or byte sequence is decoded as exactly one replacement rune
`U+FFFD` (`utf8.RuneError`) per the Go language spec's string-to-`[]rune`
conversion rules. There is no panic, no error return, and no explicit
validation step in this function.

Consequence that MUST be true and MUST be tested:
- If `s` contains a lone invalid byte (e.g. `"\xff"`), `ReverseString(s)`
  returns a string containing `"\uFFFD"` (3 bytes) in place of that byte's
  position, meaning **output byte length can be greater than input byte
  length** for invalid-UTF-8 input. This is expected, not a bug.
- This function never panics for any input `string` value (Go strings are
  always valid to range/convert over, even if the underlying bytes are not
  valid UTF-8).

No other error handling exists. There is deliberately no separate
validation function, no `error` return value, and no rejection of invalid
input — this is an accepted scope boundary, not an oversight.

## 2. Component: Tests

- **Responsibility:** Prove `ReverseString` behaves as specified across
  ASCII, multi-byte, empty, single-rune, invalid-UTF-8, and known-trade-off
  (multi-rune grapheme cluster) cases, using exact string equality — no
  approximate or partial matching.
- **File:** `reverse_test.go` (package `reverse`, same directory as
  `reverse.go`)
- **Inputs:** none (test file takes no external input; it is run via
  `go test`).
- **Outputs:** Standard Go test pass/fail result via `testing.T`; no other
  output artifacts.

### 2.1 Required test structure

Table-driven test using a slice of structs with this exact shape:

```go
type testCase struct {
    name  string // human-readable case identifier, used as subtest name
    input string
    want  string
}
```

Each case is run via `t.Run(tc.name, func(t *testing.T) { ... })`, asserting
`got := ReverseString(tc.input); got != tc.want` triggers `t.Errorf` with
both `got` and `want` shown in the message (include `%q` formatting so
invisible/multi-byte characters are visible in failure output).

### 2.2 Required test cases (minimum set — all MUST be present)

| name                     | input                          | want                            | Why |
|--------------------------|---------------------------------|----------------------------------|-----|
| `empty`                  | `""`                             | `""`                              | Boundary case, zero runes |
| `single ascii`           | `"a"`                            | `"a"`                             | Single rune is its own reverse |
| `ascii word`             | `"hello"`                        | `"olleh"`                         | Baseline correctness |
| `ascii with spaces`      | `"go is fun"`                    | `"nuf si og"`                     | Confirms whitespace runes handled normally |
| `multi-byte cjk`         | `"日本語"`                        | `"語本日"`                         | 3-byte-per-rune UTF-8, proves no byte-level corruption |
| `mixed ascii and cjk`    | `"a日b語c"`                      | `"c語b日a"`                       | Mixed-width rune boundaries |
| `accented latin`         | `"café"`                         | `"éfac"`                          | 2-byte UTF-8 rune (`é` as single precomposed code point U+00E9) |
| `emoji single rune`      | `"a😀b"`                         | `"b😀a"`                          | 4-byte UTF-8 rune (supplementary plane) round-trips as one unit |
| `palindrome`             | `"level"`                        | `"level"`                         | Confirms reversal of a palindrome is itself |
| `known trade-off: combining mark` | `"e\u0301"` (e + combining acute, NOT precomposed é) | `"\u0301e"` | Documents the accepted rune-level limitation from plan.md: this reverses to combining-mark-then-base, which is **not** visually correct (the mark has no base to attach to), but is the specified, intentional behavior. Test comment MUST reference this trade-off explicitly. |
| `invalid utf-8 byte`     | `"\xff"`                         | `"\uFFFD"`                        | Documents error-case behavior from 1.3: invalid byte becomes U+FFFD, no panic |
| `invalid utf-8 mixed with valid` | `"a\xffb"`               | `"b\uFFFDa"`                      | Confirms invalid byte is treated as exactly one replacement rune among valid neighbors |

Additional cases beyond this list are allowed; none of the above may be
removed or weakened (e.g. do not replace exact `!=` comparison with a
substring or length check).

### 2.3 Test execution error cases

- If `go test ./...` exits non-zero for any reason (compile error, any
  assertion failure, panic), the work is NOT done.
- A panic during any test case is a failure of the implementation, not an
  acceptable outcome — per 1.3, no input should ever cause a panic.

## 3. Non-goals (explicitly out of scope — do not implement)

- No grapheme-cluster-aware reversal function (e.g. no `ReverseGraphemes`).
- No CLI wrapper, `main` package, or executable.
- No `error` return value or input-validation/rejection path for invalid
  UTF-8 — the U+FFFD substitution behavior in 1.3 is the final, accepted
  behavior.
- No performance optimization or benchmark (`Benchmark...`) functions
  required; none should be added unless separately requested.
- No third-party dependencies — `go.mod` MUST have zero entries in
  `require` after this work is done (module init only, no `go get`).

## 4. Definition of Done (checklist — every item must be independently verifiable)

1. `go.mod` exists at repository root, with no `require` directives.
2. `reverse.go` exists, defines `package reverse`, exports exactly one
   function `func ReverseString(s string) string`, and has zero import
   statements.
3. `reverse_test.go` exists in the same package/directory, uses the
   `testCase` struct shape from 2.1, and contains all 13 named cases listed
   in the table in 2.2 (verify by `grep -c '"'` against the `name` column
   values, or by reading the file and checking each `name:` string
   literal is present).
4. Running `go build ./...` from the repository root exits 0 with no
   output.
5. Running `go vet ./...` from the repository root exits 0 with no output.
6. Running `go test ./... -v` from the repository root exits 0, and its
   output shows a `PASS` line for every one of the 13 required subtest
   names from 2.2 (subtest names appear as `--- PASS: TestReverseString/<name>`
   with spaces in `name` replaced by underscores, per Go's subtest naming).
7. Running `go test ./...` a second consecutive time produces the same
   pass result (i.e., no flakiness / no reliance on map iteration order or
   other nondeterminism) — the implementation in 1.1 is deterministic by
   construction, so this should always hold trivially.
8. Manually confirm double-reversal identity holds for at least one non-
   trivial multi-byte case, e.g. `ReverseString(ReverseString("日本語")) == "日本語"`,
   either as an additional test case or verified via `go run` / a scratch
   test — this specific property is not otherwise covered by the fixed
   table in 2.2 since all listed `want` values are pre-computed single-pass
   reversals.
