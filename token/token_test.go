package token

import "testing"

func TestKindString(t *testing.T) {
	for k := Kind(0); k < kindCount; k++ {
		if kindNames[k] == "" {
			t.Errorf("kind %d has no name", int(k))
		}
	}
	tests := []struct {
		k    Kind
		want string
	}{
		{Plus, "+"}, {DotTranspose, ".'"}, {KwEndTryCatch, "end_try_catch"},
		{Ne, "!="}, {Ident, "IDENT"}, {Kind(-1), "Kind(-1)"}, {kindCount, "Kind(107)"},
	}
	for _, tt := range tests {
		if tt.k == kindCount {
			if got := tt.k.String(); got[:5] != "Kind(" {
				t.Errorf("String() = %q", got)
			}
			continue
		}
		if got := tt.k.String(); got != tt.want {
			t.Errorf("Kind(%d).String() = %q, want %q", int(tt.k), got, tt.want)
		}
	}
}

func TestLookup(t *testing.T) {
	tests := []struct {
		name string
		want Kind
	}{
		{"if", KwIf}, {"end", KwEnd}, {"endfunction", KwEndfunction},
		{"unwind_protect_cleanup", KwUnwindProtectCleanup},
		{"properties", KwProperties}, {"foo", Ident}, {"If", Ident}, {"", Ident},
	}
	for _, tt := range tests {
		if got := Lookup(tt.name); got != tt.want {
			t.Errorf("Lookup(%q) = %v, want %v", tt.name, got, tt.want)
		}
	}
	for _, w := range Keywords() {
		if !Lookup(w).IsKeyword() {
			t.Errorf("Lookup(%q) is not a keyword", w)
		}
	}
}

func TestPredicates(t *testing.T) {
	tests := []struct {
		k                               Kind
		trivia, keyword, op, assign, be bool
	}{
		{Whitespace, true, false, false, false, false},
		{Continuation, true, false, false, false, false},
		{Newline, false, false, false, false, false},
		{Plus, false, false, true, false, false},
		{AddAssign, false, false, true, true, false},
		{Assign, false, false, true, true, false},
		{Colon, false, false, true, false, false},
		{Comma, false, false, false, false, false},
		{EndIndex, false, false, false, false, false},
		{KwEnd, false, true, false, false, true},
		{KwEndenumeration, false, true, false, false, true},
		{KwIf, false, true, false, false, false},
	}
	for _, tt := range tests {
		if tt.k.IsTrivia() != tt.trivia || tt.k.IsKeyword() != tt.keyword ||
			tt.k.IsOperator() != tt.op || tt.k.IsAssignOp() != tt.assign || tt.k.IsBlockEnd() != tt.be {
			t.Errorf("predicates wrong for %v", tt.k)
		}
	}
	if !KwMethods.IsClassdefSection() || KwClassdef.IsClassdefSection() {
		t.Error("IsClassdefSection wrong")
	}
}

func TestSpan(t *testing.T) {
	a := Span{Pos{0, 1, 1}, Pos{3, 1, 4}}
	b := Span{Pos{5, 2, 1}, Pos{9, 2, 5}}
	j := a.Join(b)
	if j.Start != a.Start || j.End != b.End {
		t.Errorf("Join = %v", j)
	}
	if j.Len() != 9 || a.String() != "1:1-1:4" || !a.Start.IsValid() || (Pos{}).IsValid() {
		t.Errorf("span helpers wrong: %v", j)
	}
	tok := Token{Kind: Ident, Span: a, Text: "abc"}
	if tok.String() != `IDENT("abc")` || (Token{Kind: Plus}).String() != "+" {
		t.Errorf("Token.String wrong: %s", tok)
	}
}
