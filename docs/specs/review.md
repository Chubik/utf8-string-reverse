# Review: UTF-8 String Reversal (`reverse` package)

## Method

Read `docs/specs/spec.md` in full, then `reverse.go` and `reverse_test.go`.
Independently re-ran the verification commands the spec's Definition of
Done requires, rather than trusting prior claims:

```
go build ./...          -> exits 0, no output
go vet ./...             -> exits 0, no output
go test ./... -v         -> all 13 required subtests + the double-reversal
                             test PASS
go test ./... (2nd run)  -> PASS again (no flakiness)
grep require go.mod      -> no match (zero require directives, as required)
```

All of the above matched what the spec demands. `go.mod` declares module
`reverse`, matching the `package reverse` import path used in the test
file, and `go 1.26.6`, which matches the installed toolchain
(`go version` reports `go1.26.6`) — so the module builds and tests as-is
in this environment.

## Findings

### Overall verdict

**No functional defects found.** The implementation is a 6-line function
that does exactly what section 1.1 of the spec prescribes (rune-slice,
two-pointer in-place swap, restring), has zero imports as required, and
every one of the 13 mandated test cases in section 2.2 is present,
named exactly as specified, and passes. There is no error path to
swallow: the function has no error return, no panic path, and no branch
that could silently discard a failure — it is a pure, total function
over `[]rune(s)`, which itself cannot fail for any Go `string` value.
I looked specifically for the classic bugs in this problem class
(mishandling of the middle element in odd-length slices, off-by-one in
the swap loop bound, accidentally operating on bytes instead of runes,
mutating a shared underlying array) and none are present:
`len(r)/2` correctly leaves the middle rune of an odd-length slice
untouched, and `[]rune(s)` always allocates a fresh slice so there is no
aliasing hazard.

Below are the only two observations worth recording. Neither is a defect
in the delivered code; both are minor and clearly labeled as such.

### 1. (Low / cosmetic) Test suite lacks a "single multi-byte rune" case distinct from spec 1.2's stated property

**Severity: low.**

Spec section 1.2 states as a general behavior: "Single-rune input returns
the same string unchanged." The test suite verifies this only for a
single ASCII rune (`"single ascii"`: `"a"` → `"a"`). No test passes a
single *multi-byte* rune alone (e.g. `"日"` or `"😀"`) to confirm the
same property holds when the rune is 3 or 4 bytes wide. The existing
`"multi-byte cjk"`, `"emoji single rune"`, etc. cases all embed the
multi-byte rune among other runes, so they exercise correct reversal of
sequences containing multi-byte runes, but they do not isolate the
single-rune identity property for a non-ASCII rune.

Concretely: there is no test input/output pair that would catch a
hypothetical regression where a future change to `ReverseString` handles
single-rune ASCII input as a fast-path special case (returning early)
but mishandles a single-rune slice of length 1 containing a >1-byte-wide
rune. Given the current 6-line implementation this scenario cannot
actually occur (there is no special-casing at all), so this is a test
*coverage* gap relative to the spec's stated property, not evidence of a
present bug. Adding one case such as `{name: "single cjk rune", input:
"語", want: "語"}` would close it.

### 2. (Informational, not a defect) `go.mod` pins to `go 1.26.6`, a very recent/narrow toolchain version

The spec did not mandate a specific `go` directive value, only that
`go.mod` exist with no `require` directives, which is satisfied. Pinning
to `go 1.26.6` (matching the exact installed toolchain) means the module
declares a minimum Go version that is newer than what most current CI
environments or contributors' machines are likely to have installed as
of typical Go release cadences; if this repository is ever built in an
environment with an older Go toolchain, `go build` will fail with a
"requires go >= 1.26.6" error. This is not a violation of the spec (which
imposes no version constraint) and not a bug in the reversal logic, but
it is a portability consideration worth a maintainer's attention if this
code is meant to be usable outside the exact environment it was
generated in.

## What I explicitly checked and found solid (no write-up needed beyond this)

- Two consecutive `go test ./...` runs produce identical PASS results —
  no dependence on map iteration order or other nondeterminism (there is
  none in this code).
- `go vet` is clean.
- The invalid-UTF-8 cases (`"\xff"` alone and `"a\xffb"`) both pass with
  exact `%q`-comparable output, confirming the `U+FFFD` substitution and
  byte-length-growth behavior documented in spec 1.3, and confirming no
  panic occurs.
- The double-reversal round-trip test uses a genuine multi-byte string
  (`"日本語"`), satisfying Definition-of-Done item 8; it was correctly
  *not* attempted against the invalid-UTF-8 input, since round-tripping
  through `U+FFFD` would not reconstruct the original bytes — the spec
  only requires this identity for valid UTF-8, and the implementation
  respects that boundary implicitly by omission of such a test case.
- No non-goal from section 3 was violated: no `ReverseGraphemes`, no
  `main` package, no error return, no benchmarks, no third-party
  dependencies.
