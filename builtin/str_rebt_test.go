package builtin

import (
	"reflect"
	"strings"
	"testing"
)

// TestStrEnginesAgree runs patterns both engines support through each and
// requires identical matches.
func TestStrEnginesAgree(t *testing.T) {
	cases := []struct{ pat, text string }{
		{`\d+`, "ab12cd345"},
		{`(\w+)=(\w+)`, "key=value a=b"},
		{`<.*?>`, "<a><b>"},
		{`<.*>`, "<a><b>"},
		{`[a-z]+|\d+`, "foo123 bar"},
		{`^\s+|\s+$`, "  trim  "},
		{`(a|ab)(c|bcd)(d*)`, "abcd"},
		{`(?<y>\d{4})-(?<m>\d{2})`, "on 2024-01-15"},
		{`[[:alpha:]_][[:alnum:]_]*`, "x1 = _y + 22"},
		{`[^,]+`, "a,b,,c"},
		{`\bfoo\b`, "foo food foo"},
		{`a{2,3}`, "aaaaaaa"},
		{`(?i)HeLLo`, "say hello"},
		{`x*`, "abc"},
		{`[\]\-a]+`, "a-]b"},
		{`\.\*\?`, "a.*?b"},
		{`(a)|(b)`, "ab"},
		{`(\w)(\d)?`, "a1b"},
	}
	for _, tc := range cases {
		for _, empty := range []bool{false, true} {
			o := strReOpts{dotAll: true}
			fast, err := strReCompile(tc.pat, o)
			if err != nil || fast.re == nil {
				t.Errorf("%q: RE2 path not used (err %v)", tc.pat, err)
				continue
			}
			bt, err := strBtCompile(tc.pat, o)
			if err != nil {
				t.Errorf("%q: backtracker: %v", tc.pat, err)
				continue
			}
			want, _ := fast.findAll([]byte(tc.text), false, empty)
			got, err := bt.findAll([]byte(tc.text), false, empty)
			if err != nil {
				t.Errorf("%q: %v", tc.pat, err)
			}
			if !empty && !reflect.DeepEqual(got, want) {
				t.Errorf("%q on %q: backtracker %v, RE2 %v", tc.pat, tc.text, got, want)
			}
			if empty && len(got) < len(want) {
				t.Errorf("%q on %q (emptymatch): backtracker %v, RE2 %v", tc.pat, tc.text, got, want)
			}
		}
	}
}

func TestStrReTranslate(t *testing.T) {
	cases := []struct {
		pat, want string
		ok        bool
	}{
		{`(?<name>\w+)`, `(?P<name>\w+)`, true},
		{`\<word\>`, `\bword\b`, true},
		{`a\/b\ c`, `a/b c`, true},
		{`[\b\h]`, `[\x08 \t]`, true},
		{`a{,2}`, `a\{,2}`, true},
		{`(?#note)ab`, `ab`, true},
		{`\Qa.b\E+`, `a\.b+`, true},
		{`(?=a)`, ``, false},
		{`(?<=a)b`, ``, false},
		{`(a)\1`, ``, false},
		{`a++`, ``, false},
		{`(?>a)`, ``, false},
	}
	for _, tc := range cases {
		got, ok := strReTranslate(tc.pat, false)
		if ok != tc.ok || (ok && got != tc.want) {
			t.Errorf("translate(%q) = %q, %v; want %q, %v", tc.pat, got, ok, tc.want, tc.ok)
		}
	}
	if got, ok := strReTranslate("a b # c\n d", true); !ok || got != "abd" {
		t.Errorf("freespacing: got %q, %v", got, ok)
	}
}

// TestStrBacktrackerLimit checks that a pathological pattern ends with an
// error instead of running (or recursing) without bound.
func TestStrBacktrackerLimit(t *testing.T) {
	bt, err := strBtCompile(`(a+)+\1b`, strReOpts{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := bt.findAll([]byte(strings.Repeat("a", 40)), false, false); err == nil {
		t.Error("expected a step-limit error")
	}
	deep, err := strBtCompile(`(?:(a)|b)*(?=c)`, strReOpts{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := deep.findAll([]byte(strings.Repeat("ab", 200_000)), true, false); err == nil {
		t.Error("expected a depth-limit error")
	}
}

func TestStrParseDouble(t *testing.T) {
	cases := []struct {
		in     string
		re, im float64
		ok     bool
	}{
		{"1e3", 1000, 0, true}, {"-.1e-5", -1e-6, 0, true}, {"1d2", 0, 0, false},
		{"i", 0, 1, true}, {"-j", 0, -1, true}, {"2 + 3i", 2, 3, true}, {"3i+2", 2, 3, true},
		{"1 - i*4", 1, -4, true}, {"4*i", 0, 4, true}, {"1,222.5", 1222.5, 0, true},
		{"", 0, 0, false}, {"1 2", 0, 0, false}, {"1+2", 0, 0, false}, {"1e", 0, 0, false},
		{".", 0, 0, false}, {"--1", 1, 0, true}, {"2i+3i", 0, 0, false}, {"0x10", 0, 0, false},
	}
	for _, tc := range cases {
		z, _, ok := strParseDouble(tc.in)
		if ok != tc.ok || (ok && (real(z) != tc.re || imag(z) != tc.im)) {
			t.Errorf("strParseDouble(%q) = %v, %v; want (%g%+gi), %v", tc.in, z, ok, tc.re, tc.im, tc.ok)
		}
	}
}
