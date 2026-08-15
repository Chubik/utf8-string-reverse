package reverse

import "testing"

type testCase struct {
	name  string
	input string
	want  string
}

func TestReverseString(t *testing.T) {
	cases := []testCase{
		{name: "empty", input: "", want: ""},
		{name: "single ascii", input: "a", want: "a"},
		{name: "ascii word", input: "hello", want: "olleh"},
		{name: "ascii with spaces", input: "go is fun", want: "nuf si og"},
		{name: "multi-byte cjk", input: "日本語", want: "語本日"},
		{name: "mixed ascii and cjk", input: "a日b語c", want: "c語b日a"},
		{name: "accented latin", input: "café", want: "éfac"},
		{name: "emoji single rune", input: "a😀b", want: "b😀a"},
		{name: "palindrome", input: "level", want: "level"},
		// known trade-off: reversing "e" + combining acute yields
		// combining-mark-then-base, which is not visually correct since
		// the mark has no base to attach to, but is the intentional,
		// specified rune-level reversal behavior.
		{name: "known trade-off: combining mark", input: "e\u0301", want: "\u0301e"},
		{name: "invalid utf-8 byte", input: "\xff", want: "\uFFFD"},
		{name: "invalid utf-8 mixed with valid", input: "a\xffb", want: "b\uFFFDa"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ReverseString(tc.input)
			if got != tc.want {
				t.Errorf("ReverseString(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestReverseStringDoubleReversal(t *testing.T) {
	s := "日本語"
	if got := ReverseString(ReverseString(s)); got != s {
		t.Errorf("ReverseString(ReverseString(%q)) = %q, want %q", s, got, s)
	}
}
