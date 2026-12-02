package lexer

import (
	"strings"
	"testing"

	"github.com/gdey/goctave/token"
)

// render formats the significant tokens of src compactly:
// identifiers as id:x, numbers as num:1, strings as str:<value>, command
// words as word:<value>, keywords as kw:if, the whitespace element
// separator as <,>, newlines as NL, index end as END, operators verbatim.
func render(toks []token.Token) string {
	var parts []string
	for _, t := range toks {
		switch k := t.Kind; {
		case k.IsTrivia(), k == token.EOF:
		case k == token.Ident:
			parts = append(parts, "id:"+t.Text)
		case k == token.Number:
			parts = append(parts, "num:"+t.Text)
		case k == token.String:
			parts = append(parts, "str:<"+t.Value+">")
		case k == token.CmdWord:
			parts = append(parts, "word:<"+t.Value+">")
		case k == token.ImplicitComma:
			parts = append(parts, "<,>")
		case k == token.Newline:
			parts = append(parts, "NL")
		case k == token.EndIndex:
			parts = append(parts, "END")
		case k == token.Illegal:
			parts = append(parts, "ILLEGAL")
		case k.IsKeyword():
			parts = append(parts, "kw:"+t.Text)
		default:
			parts = append(parts, t.Text)
		}
	}
	return strings.Join(parts, " ")
}

// checkTiling verifies that the tokens reproduce src and that spans are
// contiguous, ordered and carry consistent line/column information.
func checkTiling(t testing.TB, src string, toks []token.Token) {
	t.Helper()
	var b strings.Builder
	off, line, col := 0, 1, 1
	for i, tok := range toks {
		if tok.Span.Start.Offset != off {
			t.Fatalf("token %d (%v) starts at %d, want %d (src %q)", i, tok, tok.Span.Start.Offset, off, src)
		}
		if tok.Span.Start.Line != line || tok.Span.Start.Col != col {
			t.Fatalf("token %d (%v) at %v, want %d:%d (src %q)", i, tok, tok.Span.Start, line, col, src)
		}
		if tok.Span.End.Offset < off || tok.Span.End.Offset > len(src) {
			t.Fatalf("token %d (%v) ends out of range (src %q)", i, tok, src)
		}
		if got := src[tok.Span.Start.Offset:tok.Span.End.Offset]; got != tok.Text {
			t.Fatalf("token %d text %q does not match span text %q", i, tok.Text, got)
		}
		for j := 0; j < len(tok.Text); j++ {
			c := tok.Text[j]
			if c == '\n' || (c == '\r' && (off+j+1 >= len(src) || src[off+j+1] != '\n')) {
				line++
				col = 1
			} else {
				col++
			}
		}
		off = tok.Span.End.Offset
		if tok.Span.End.Line != line || tok.Span.End.Col != col {
			t.Fatalf("token %d (%v) ends at %v, want %d:%d (src %q)", i, tok, tok.Span.End, line, col, src)
		}
		b.WriteString(tok.Text)
	}
	if b.String() != src {
		t.Fatalf("tokens do not tile input:\n got %q\nwant %q", b.String(), src)
	}
	if n := len(toks); n == 0 || toks[n-1].Kind != token.EOF {
		t.Fatalf("token stream does not end with EOF (src %q)", src)
	}
}

type lexCase struct {
	src  string
	want string
}

func runCases(t *testing.T, cases []lexCase) {
	t.Helper()
	for _, tc := range cases {
		toks, _ := Tokenize([]byte(tc.src))
		checkTiling(t, tc.src, toks)
		if got := render(toks); got != tc.want {
			t.Errorf("Tokenize(%q)\n got: %s\nwant: %s", tc.src, got, tc.want)
		}
	}
}

func TestTransposeVsString(t *testing.T) {
	runCases(t, []lexCase{
		{"a'", "id:a '"},
		{"a.'", "id:a .'"},
		{"a'*b'", "id:a ' * id:b '"},
		{"a''", "id:a ' '"},
		{"a.''", "id:a .' '"},
		{"x = 'it''s'", "id:x = str:<it's>"},
		{"x = a';", "id:x = id:a ' ;"},
		{"x = a ';", "id:x = id:a ' ;"},
		{"y = (a+b)'", "id:y = ( id:a + id:b ) '"},
		{"y = [1 2]'", "id:y = [ num:1 <,> num:2 ] '"},
		{"y = {1}'", "id:y = { num:1 } '"},
		{"y = 3'", "id:y = num:3 '"},
		{"y = x(end)'", "id:y = id:x ( END ) '"},
		{"y = x(end')", "id:y = id:x ( END ' )"},
		{"y = \"s\"'", "id:y = str:<s> '"},
		{"f('a', 'b')", "id:f ( str:<a> , str:<b> )"},
		{"x = ['a' 'b']", "id:x = [ str:<a> <,> str:<b> ]"},
		{"x = ['a','b']", "id:x = [ str:<a> , str:<b> ]"},
		{"disp(x'); y = 'q';", "id:disp ( id:x ' ) ; id:y = str:<q> ;"},
		{"if x' == 'a', end", "kw:if id:x ' == str:<a> , kw:end"},
		{"a.^b'", "id:a .^ id:b '"},
		{"s.x'", "id:s . id:x '"},
		{"case 'abc'", "kw:case str:<abc>"},
		{"x = ''", "id:x = str:<>"},
		{"x = ''''", "id:x = str:<'>"},
		{"x = '%not a comment'", "id:x = str:<%not a comment>"},
		{"x = \"#not\" # yes", "id:x = str:<#not>"},
		{"a'\n'str'", "id:a ' NL str:<str>"},
	})
}

// A quote directly after the parameter list of an anonymous function opens
// a string: the list is not an operand and cannot be transposed.
func TestAnonParamsThenString(t *testing.T) {
	runCases(t, []lexCase{
		{"f = @(x) 'str'", "id:f = @ ( id:x ) str:<str>"},
		{"f = @(x)'str'", "id:f = @ ( id:x ) str:<str>"},
		{"g = @() 'a'", "id:g = @ ( ) str:<a>"},
		{"g = @()'it''s'", "id:g = @ ( ) str:<it's>"},
		{"h = @(x) ['a', 'b']", "id:h = @ ( id:x ) [ str:<a> , str:<b> ]"},
		{"h = @(x) ['a' 'b']", "id:h = @ ( id:x ) [ str:<a> <,> str:<b> ]"},
		{"cellfun(@(s) 'x', c, 'UniformOutput', false)",
			"id:cellfun ( @ ( id:s ) str:<x> , id:c , str:<UniformOutput> , id:false )"},
		{"c = {@(x) 'a', @(y)'b'}", "id:c = { @ ( id:x ) str:<a> , @ ( id:y ) str:<b> }"},
		{"f = @(x, y) 'a''b'", "id:f = @ ( id:x , id:y ) str:<a'b>"},
		{"f = @(x) ...\n 'str'", "id:f = @ ( id:x ) str:<str>"},
		// The body still transposes as usual, and so does an ordinary ")".
		{"f = @(x) x'", "id:f = @ ( id:x ) id:x '"},
		{"f = @(x) (x)'", "id:f = @ ( id:x ) ( id:x ) '"},
		{"f = @(x) 'a'; y = x'", "id:f = @ ( id:x ) str:<a> ; id:y = id:x '"},
		{"f = @(x) 'a''", "id:f = @ ( id:x ) str:<a'>"},
		{"y = g(@(x) x)'", "id:y = id:g ( @ ( id:x ) id:x ) '"},
		{"y = (@sin)'", "id:y = ( @ id:sin ) '"},
		{"@(x)\n'str'", "@ ( id:x ) NL str:<str>"},
	})
}

func TestMatrixWhitespace(t *testing.T) {
	runCases(t, []lexCase{
		{"[1 -2]", "[ num:1 <,> - num:2 ]"},
		{"[1 - 2]", "[ num:1 - num:2 ]"},
		{"[1 -  2]", "[ num:1 - num:2 ]"},
		{"[1 , -2]", "[ num:1 , - num:2 ]"},
		{"[1 +2]", "[ num:1 <,> + num:2 ]"},
		{"[1 + 2]", "[ num:1 + num:2 ]"},
		{"[1+2]", "[ num:1 + num:2 ]"},
		{"[1 -2 + 3]", "[ num:1 <,> - num:2 + num:3 ]"},
		{"[a' b']", "[ id:a ' <,> id:b ' ]"},
		{"[a ' b']", "[ id:a <,> str:< b> ]"},
		{"[a ', b']", "[ id:a <,> str:<, b> ]"},
		{"[a', b']", "[ id:a ' , id:b ' ]"},
		{"{@(x) x+1, 'a'}", "{ @ ( id:x ) id:x + num:1 , str:<a> }"},
		{"{@sin @cos}", "{ @ id:sin <,> @ id:cos }"},
		{"[f(1, 2) 3]", "[ id:f ( num:1 , num:2 ) <,> num:3 ]"},
		{"[f(1 -2) 3]", "[ id:f ( num:1 - num:2 ) <,> num:3 ]"},
		{"[f (1)]", "[ id:f <,> ( num:1 ) ]"},
		{"[x.y z]", "[ id:x . id:y <,> id:z ]"},
		{"[1 2\n3 4]", "[ num:1 <,> num:2 NL num:3 <,> num:4 ]"},
		{"[1 2; 3 4]", "[ num:1 <,> num:2 ; num:3 <,> num:4 ]"},
		{"[1, 2, ...\n 3]", "[ num:1 , num:2 , num:3 ]"},
		{"[1 2 ...\n 3]", "[ num:1 <,> num:2 <,> num:3 ]"},
		{"[a{1} b]", "[ id:a { num:1 } <,> id:b ]"},
		{"{1 'two' [3 4]}", "{ num:1 <,> str:<two> <,> [ num:3 <,> num:4 ] }"},
		{"[1 .5]", "[ num:1 <,> num:.5 ]"},
		{"[a .* b]", "[ id:a .* id:b ]"},
		{"[a ~= b]", "[ id:a ~= id:b ]"},
		{"[a ~b]", "[ id:a <,> ~ id:b ]"},
		{"[a !b]", "[ id:a <,> ! id:b ]"},
		{"[a == b]", "[ id:a == id:b ]"},
		{"[a : b]", "[ id:a : id:b ]"},
		{"[x' y']", "[ id:x ' <,> id:y ' ]"},
		{"[x.' y.']", "[ id:x .' <,> id:y .' ]"},
		{"[(1) (2)]", "[ ( num:1 ) <,> ( num:2 ) ]"},
		{"[\"a\" \"b\"]", "[ str:<a> <,> str:<b> ]"},
		{"[ 1 2 ]", "[ num:1 <,> num:2 ]"},
		{"[~, i] = max(x)", "[ ~ , id:i ] = id:max ( id:x )"},
		{"[a, ~] = f", "[ id:a , ~ ] = id:f"},
		{"a(1, [2 3], x -1)", "id:a ( num:1 , [ num:2 <,> num:3 ] , id:x - num:1 )"},
		{"x([1 end])", "id:x ( [ num:1 <,> END ] )"},
		{"[1 % c\n 2]", "[ num:1 NL num:2 ]"},
		{"c{1 2}", "id:c { num:1 <,> num:2 }"},
		{"[a - ...\n b]", "[ id:a - id:b ]"},
		{"[a -...\n b]", "[ id:a - id:b ]"},
	})
}

func TestEndAndKeywords(t *testing.T) {
	runCases(t, []lexCase{
		{"a(end)", "id:a ( END )"},
		{"a(end-1, :)", "id:a ( END - num:1 , : )"},
		{"a(1:end)", "id:a ( num:1 : END )"},
		{"c{end}", "id:c { END }"},
		{"x.end", "id:x . id:end"},
		{"s.if = 1", "id:s . id:if = num:1"},
		{"s.for.while", "id:s . id:for . id:while"},
		{"if x, end", "kw:if id:x , kw:end"},
		{"while a(end) end", "kw:while id:a ( END ) kw:end"},
		{"endif endwhile endfor endfunction endswitch end_try_catch end_unwind_protect",
			"kw:endif kw:endwhile kw:endfor kw:endfunction kw:endswitch kw:end_try_catch kw:end_unwind_protect"},
		{"for parfor endparfor do until switch case otherwise", "kw:for kw:parfor kw:endparfor kw:do kw:until kw:switch kw:case kw:otherwise"},
		{"function return break continue global persistent", "kw:function kw:return kw:break kw:continue kw:global kw:persistent"},
		{"try catch unwind_protect unwind_protect_cleanup", "kw:try kw:catch kw:unwind_protect kw:unwind_protect_cleanup"},
		{"x = properties(obj)", "id:x = id:properties ( id:obj )"},
		{"methods(x); events = 1; enumeration", "id:methods ( id:x ) ; id:events = num:1 ; id:enumeration"},
		{"classdef A\nproperties\nx\nend\nmethods\nfunction f(o)\nproperties(o);\nend\nend\nend\nproperties(1)",
			"kw:classdef id:A NL kw:properties NL id:x NL kw:end NL kw:methods NL kw:function id:f ( id:o ) NL id:properties ( id:o ) ; NL kw:end NL kw:end NL kw:end NL id:properties ( num:1 )"},
		{"classdef A\nevents\nE\nendevents\nenumeration\nR\nendenumeration\nendclassdef",
			"kw:classdef id:A NL kw:events NL id:E NL kw:endevents NL kw:enumeration NL id:R NL kw:endenumeration NL kw:endclassdef"},
		// A keyword inside brackets means a bracket was never closed.
		{"x = (1 +\nif y, end", "id:x = ( num:1 + kw:if id:y , kw:end"},
		{"if a\n x = (1\nend\ny = 2", "kw:if id:a NL id:x = ( num:1 kw:end NL id:y = num:2"},
	})
}

func TestComments(t *testing.T) {
	runCases(t, []lexCase{
		{"x = 1 % comment\ny", "id:x = num:1 NL id:y"},
		{"x = 1 # comment", "id:x = num:1"},
		{"%{\nblock\n%}\nx", "NL id:x"},
		{"#{\nblock\n#}\nx", "NL id:x"},
		{"%{\nouter\n%{\ninner\n%}\nstill\n%}\nx", "NL id:x"},
		{"  %{  \n a = 1\n  %}  \nx", "NL id:x"},
		{"%{ not a block\nx", "NL id:x"},
		{"x = 1 %{\ny = 2\n%}\nz", "id:x = num:1 NL id:y = num:2 NL NL id:z"},
		{"x = 1; ... trailing comment\n y", "id:x = num:1 ; id:y"},
		{"x = 1 + ... c\n 2", "id:x = num:1 + num:2"},
		{"x = [1 ... c\n 2]", "id:x = [ num:1 <,> num:2 ]"},
		{"f(1, ...\n  2)", "id:f ( num:1 , num:2 )"},
		{"f(1,\n  2)", "id:f ( num:1 , num:2 )"},
		{"x = 1...\n+2", "id:x = num:1 + num:2"},
		{"x = a \\\n + b", "id:x = id:a + id:b"},
		{"x = a \\ b", "id:x = id:a \\ id:b"},
		{"#!/usr/bin/octave\nx", "NL id:x"},
	})
	toks, errs := Tokenize([]byte("%{\nnever closed\nx = 1"))
	checkTiling(t, "%{\nnever closed\nx = 1", toks)
	if len(errs) != 1 || !strings.Contains(errs[0].Msg, "unterminated block comment") {
		t.Errorf("want unterminated block comment error, got %v", errs)
	}
	kinds := func(src string) []token.Kind {
		toks, _ := Tokenize([]byte(src))
		var ks []token.Kind
		for _, tk := range toks {
			ks = append(ks, tk.Kind)
		}
		return ks
	}
	got := kinds("%{\nb\n%}\nx % c ... \n")
	want := []token.Kind{token.BlockComment, token.Newline, token.Ident, token.Whitespace, token.Comment, token.Newline, token.EOF}
	if len(got) != len(want) {
		t.Fatalf("kinds = %v, want %v", got, want)
	}
	for i := range got {
		if got[i] != want[i] {
			t.Errorf("kind %d = %v, want %v", i, got[i], want[i])
		}
	}
	// Continuation token holds the comment text and the newline.
	toks, _ = Tokenize([]byte("a ... note\nb"))
	if toks[2].Kind != token.Continuation || toks[2].Text != "... note\n" {
		t.Errorf("continuation token = %v %q", toks[2].Kind, toks[2].Text)
	}
	// A newline inside parentheses is trivia.
	toks, _ = Tokenize([]byte("f(1,\n2)"))
	if toks[4].Kind != token.LineBreak {
		t.Errorf("newline in parens = %v, want LineBreak", toks[4].Kind)
	}
}

func TestStrings(t *testing.T) {
	runCases(t, []lexCase{
		{`"a\tb"`, "str:<a\tb>"},
		{`"line\n"`, "str:<line\n>"},
		{`"q\"q"`, `str:<q"q>`},
		{`"q""q"`, `str:<q"q>`},
		{`"back\\slash"`, `str:<back\slash>`},
		{`"\a\r\0"`, "str:<\a\r\x00>"},
		{`"\101\x41\x4a"`, "str:<AAJ>"},
		{`"\q"`, "str:<q>"},
		{`'a\tb'`, `str:<a\tb>`},
		{`'say "hi"'`, `str:<say "hi">`},
		{`"it's"`, "str:<it's>"},
		{`x = "a" + 'b'`, "id:x = str:<a> + str:<b>"},
		{`printf("%d\n", x)`, "id:printf ( str:<%d\n> , id:x )"},
	})
	for _, src := range []string{`x = 'abc`, `x = "abc`, "x = 'abc\ny = 1", `x = "abc\`} {
		toks, errs := Tokenize([]byte(src))
		checkTiling(t, src, toks)
		if len(errs) != 1 || !strings.Contains(errs[0].Msg, "unterminated") {
			t.Errorf("Tokenize(%q) errors = %v, want one unterminated-string error", src, errs)
		}
	}
}

func TestNumbers(t *testing.T) {
	runCases(t, []lexCase{
		{"1e3", "num:1e3"},
		{"1E+3 2e-4 3d2 4D-1", "num:1E+3 num:2e-4 num:3d2 num:4D-1"},
		{"0x1F 0XaB 0b101 0B11", "num:0x1F num:0XaB num:0b101 num:0B11"},
		{"0xFFu8 0b1s16", "num:0xFFu8 num:0b1s16"},
		{"3i 2.5j 1e3I 4J", "num:3i num:2.5j num:1e3I num:4J"},
		{"1.e3", "num:1.e3"},
		{".5 5. 1.25", "num:.5 num:5. num:1.25"},
		{"1..^2", "num:1. .^ num:2"},
		{"1.^2", "num:1 .^ num:2"},
		{"1.*x", "num:1 .* id:x"},
		{"1./x", "num:1 ./ id:x"},
		{"1.\\x", "num:1 .\\ id:x"},
		{"1.'", "num:1 .'"},
		{"2.5.^x", "num:2.5 .^ id:x"},
		{"1:3", "num:1 : num:3"},
		{"1e", "num:1 id:e"},
		{"3if", "num:3 kw:if"},
		{"3in", "num:3 id:in"},
		{"x(1).y", "id:x ( num:1 ) . id:y"},
		{"1+2i", "num:1 + num:2i"},
		{"0x", "num:0 id:x"},
	})
}

func TestOperators(t *testing.T) {
	runCases(t, []lexCase{
		{"a + b - c * d / e \\ f ^ g", "id:a + id:b - id:c * id:d / id:e \\ id:f ^ id:g"},
		{"a .* b ./ c .\\ d .^ e", "id:a .* id:b ./ id:c .\\ id:d .^ id:e"},
		{"a ** b .** c", "id:a ** id:b .** id:c"},
		{"a == b ~= c != d <= e >= f < g > h", "id:a == id:b ~= id:c != id:d <= id:e >= id:f < id:g > id:h"},
		{"a && b || c & d | e", "id:a && id:b || id:c & id:d | id:e"},
		{"!x", "! id:x"},
		{"~x", "~ id:x"},
		{"x!=y", "id:x != id:y"},
		{"x~=y", "id:x ~= id:y"},
		{"x++; y--; ++x; --y", "id:x ++ ; id:y -- ; ++ id:x ; -- id:y"},
		{"x += 1; x -= 1; x *= 2; x /= 2; x ^= 2; x |= 1; x &= 1",
			"id:x += num:1 ; id:x -= num:1 ; id:x *= num:2 ; id:x /= num:2 ; id:x ^= num:2 ; id:x |= num:1 ; id:x &= num:1"},
		{"f = @sin; g = @(x) x;", "id:f = @ id:sin ; id:g = @ ( id:x ) id:x ;"},
		{"s.(name)", "id:s . ( id:name )"},
		{"a(:, 1)", "id:a ( : , num:1 )"},
		{"x = $", "id:x = ILLEGAL"},
		{"x = é", "id:x = ILLEGAL"},
	})
	if _, errs := Tokenize([]byte("x = $")); len(errs) != 1 {
		t.Errorf("want one error for invalid character, got %v", errs)
	}
	toks, _ := Tokenize([]byte("x!=y ~=z"))
	sig := Significant(toks)
	if sig[1].Kind != token.Ne || sig[3].Kind != token.Ne {
		t.Errorf("both spellings of not-equal should be token.Ne: %v %v", sig[1].Kind, sig[3].Kind)
	}
}

func TestCommandSyntax(t *testing.T) {
	runCases(t, []lexCase{
		{"hold on", "id:hold word:<on>"},
		{"format long", "id:format word:<long>"},
		{"close all", "id:close word:<all>"},
		{"pkg load statistics", "id:pkg word:<load> word:<statistics>"},
		{"disp hello", "id:disp word:<hello>"},
		{"hold on;", "id:hold word:<on> ;"},
		{"hold on, x = 1", "id:hold word:<on> , id:x = num:1"},
		{"hold on % comment\nx", "id:hold word:<on> NL id:x"},
		{"disp 'hello world'", "id:disp word:<hello world>"},
		{"disp \"a\\tb\" c", "id:disp word:<a\tb> word:<c>"},
		{"print -dpng out.png", "id:print word:<-dpng> word:<out.png>"},
		{"x -1", "id:x word:<-1>"},
		{"x - 1", "id:x - num:1"},
		{"x -1\nx = 2;\nx -1", "id:x word:<-1> NL id:x = num:2 ; NL id:x - num:1"},
		{"a = 1", "id:a = num:1"},
		{"a == 1", "id:a == num:1"},
		{"a ==1", "id:a word:<==1>"},
		{"a (1)", "id:a ( num:1 )"},
		{"a .* b", "id:a .* id:b"},
		{"a += 1", "id:a += num:1"},
		{"a ++", "id:a ++"},
		{"a ++;", "id:a word:<++> ;"},
		{"a ++", "id:a ++"},
		{"m .*= 2", "id:m .*= num:2"},
		{"a'", "id:a '"},
		{"a", "id:a"},
		{"a ;", "id:a ;"},
		{"a % c", "id:a"},
		{"cd /tmp", "id:cd word:</tmp>"},
		{"axis equal tight", "id:axis word:<equal> word:<tight>"},
		{"x = 3; hold off", "id:x = num:3 ; id:hold word:<off>"},
		{"if c, hold on, end", "kw:if id:c , id:hold word:<on> , kw:end"},
		{"try\n graphics_toolkit gnuplot\ncatch\nend", "kw:try NL id:graphics_toolkit word:<gnuplot> NL kw:catch NL kw:end"},
		{"f(hold on)", "id:f ( id:hold id:on )"},
		{"global a\na -1", "kw:global id:a NL id:a - num:1"},
		{"for k = 1:3\nk -1\nend", "kw:for id:k = num:1 : num:3 NL id:k - num:1 NL kw:end"},
		{"function r = f(a)\na -1\nr -1\nf -1", "kw:function id:r = id:f ( id:a ) NL id:a - num:1 NL id:r - num:1 NL id:f word:<-1>"},
		{"[q, w] = deal(1);\nq -1\nw -1", "[ id:q , id:w ] = id:deal ( num:1 ) ; NL id:q - num:1 NL id:w - num:1"},
		{"grid on ...\n minor", "id:grid word:<on> word:<minor>"},
		{"disp [1, 2]", "id:disp word:<[1, 2]>"},
		{"x ...\n  = 3", "id:x = num:3"},
	})
	// The variable oracle overrides the built-in tracking.
	l := New([]byte("x -1\ny -1"))
	l.IsVariable = func(name string) bool { return name == "x" }
	var toks []token.Token
	for {
		tk := l.Next()
		toks = append(toks, tk)
		if tk.Kind == token.EOF {
			break
		}
	}
	if got, want := render(toks), "id:x - num:1 NL id:y word:<-1>"; got != want {
		t.Errorf("IsVariable: got %s, want %s", got, want)
	}
}

func TestIsCommandSyntax(t *testing.T) {
	tests := []struct {
		rest string // text after the identifier
		want bool
	}{
		{" on", true}, {" -1", true}, {" - 1", false}, {" = 1", false},
		{" == 1", false}, {" ==1", true}, {" (1)", false}, {"", false},
		{"(1)", false}, {" ", false}, {" ;", false}, {" % c", false},
		{" 'str'", true}, {" + ...", false}, {" ~= b", false}, {" ~b", true},
		{" .5", true}, {" ./ b", false}, {" [1 2]", true}, {" {1}", true},
		{" @sin", true}, {" :", false}, {" :b", true}, {" && b", false},
		{" 1", true}, {" /tmp", true}, {" / b", false}, {" < b", false},
		{" <b>", true}, {" ' b", true},
	}
	for _, tt := range tests {
		src := "name" + tt.rest + "\nnext line"
		if got := IsCommandSyntax([]byte(src), 4); got != tt.want {
			t.Errorf("IsCommandSyntax(%q) = %v, want %v", tt.rest, got, tt.want)
		}
	}
	if IsCommandSyntax([]byte("x"), 5) || IsCommandSyntax(nil, 0) || IsCommandSyntax([]byte("x"), -1) {
		t.Error("out-of-range offsets must report false")
	}
}

func TestScanCommandWords(t *testing.T) {
	src := []byte("pkg load 'my pkg' -v; x = 1")
	toks := ScanCommandWords(src, token.Pos{Offset: 3, Line: 1, Col: 4})
	if got, want := render(toks), "word:<load> word:<my pkg> word:<-v>"; got != want {
		t.Errorf("ScanCommandWords = %s, want %s", got, want)
	}
	last := toks[len(toks)-1]
	if last.Span.End.Offset != 20 || last.Span.End.Col != 21 {
		t.Errorf("last word ends at %v", last.Span.End)
	}
	if ScanCommandWords(src, token.Pos{Offset: 99, Line: 1, Col: 100}) != nil {
		t.Error("out-of-range start must return nil")
	}
}

func TestPositions(t *testing.T) {
	src := "x = 1;\r\n  y = [2\n3];\rz"
	toks, _ := Tokenize([]byte(src))
	checkTiling(t, src, toks)
	want := map[string]token.Pos{
		"x": {Offset: 0, Line: 1, Col: 1},
		"y": {Offset: 10, Line: 2, Col: 3},
		"3": {Offset: 17, Line: 3, Col: 1},
		"z": {Offset: 21, Line: 4, Col: 1},
	}
	for _, tk := range toks {
		if w, ok := want[tk.Text]; ok && tk.Span.Start != w {
			t.Errorf("%q starts at %+v, want %+v", tk.Text, tk.Span.Start, w)
		}
	}
}

func TestSaveRestoreAndRecover(t *testing.T) {
	l := New([]byte("a = (1 +\nb = 2\n"))
	var first []token.Token
	for i := 0; i < 4; i++ {
		first = append(first, l.Next())
	}
	st := l.Save()
	var run1 []token.Token
	for i := 0; i < 6; i++ {
		run1 = append(run1, l.Next())
	}
	l.Restore(st)
	for i := 0; i < 6; i++ {
		if got := l.Next(); got != run1[i] {
			t.Fatalf("after Restore token %d = %v, want %v", i, got, run1[i])
		}
	}
	if l.Depth() != 1 {
		t.Fatalf("Depth = %d, want 1", l.Depth())
	}
	// Recover at the start of line 2 makes "b = 2" a statement again.
	l.Recover(token.Pos{Offset: 9, Line: 2, Col: 1})
	if l.Depth() != 0 {
		t.Fatalf("Depth after Recover = %d", l.Depth())
	}
	var rest []token.Token
	for {
		tk := l.Next()
		rest = append(rest, tk)
		if tk.Kind == token.EOF {
			break
		}
	}
	if got, want := render(rest), "id:b = num:2 NL"; got != want {
		t.Errorf("after Recover: %s, want %s", got, want)
	}
}

func TestEmptyAndEOF(t *testing.T) {
	toks, errs := Tokenize(nil)
	if len(toks) != 1 || toks[0].Kind != token.EOF || len(errs) != 0 {
		t.Errorf("Tokenize(nil) = %v, %v", toks, errs)
	}
	l := New([]byte("x"))
	l.Next()
	for i := 0; i < 3; i++ {
		if tk := l.Next(); tk.Kind != token.EOF || tk.Span.Start.Offset != 1 {
			t.Errorf("repeated EOF = %v", tk)
		}
	}
}
