package builtin_test

import "testing"

func TestStrRegexp(t *testing.T) {
	strRun(t, []strCase{
		{"match", `m = regexp('ab12cd345', '\d+', 'match'); printf("%d %s %s\n", numel(m), m{:})`, "2 12 345\n"},
		{"start default", `disp(regexp('hello world', 'o'))`, "   5   8\n"},
		{"start end", `[s, e] = regexp('hello world', 'o\w*'); printf("%d %d | %d %d\n", s, e)`, "5 8 | 5 11\n"},
		{"once", `disp(regexp('abc', 'b', 'match', 'once')); x = regexp('abc', 'z', 'match', 'once'); printf("%d %s\n", isempty(x), class(x))`, "b\n1 char\n"},
		{"no match", `m = regexp('abc', 'z', 'match'); printf("%d %d %s\n", size(m), class(m)); s = regexp('abc', 'z'); printf("%d %d\n", size(s))`, "1 0 cell\n1 0\n"},
		{"regexpi", `printf("%d\n", regexpi('ABC', 'b'))`, "2\n"},
		{"ignorecase option", `printf("%d\n", regexp('ABC', 'b', 'ignorecase'))`, "2\n"},
		{"lazy greedy", `m = regexp('<a><b>', '<.*?>', 'match'); n = regexp('<a><b>', '<.*>', 'match'); printf("%d %d\n", numel(m), numel(n))`, "2 1\n"},
		{"tokens", `tok = regexp('a=1,b=2', '(\w)=(\d)', 'tokens'); printf("%d %s %s\n", numel(tok), tok{2}{1}, tok{2}{2})`, "2 b 2\n"},
		{"tokens once", `t = regexp('key=value', '(\w+)=(\w+)', 'tokens', 'once'); printf("%d %s %s\n", numel(t), t{1}, t{2})`, "2 key value\n"},
		{"tokens without groups", `t = regexp('ab', '\w', 'tokens'); printf("%d %d %d\n", numel(t), size(t{1}))`, "2 1 0\n"},
		{"names", `nm = regexp('John 25', '(?<name>\w+)\s(?<age>\d+)', 'names'); printf("%s %s\n", nm.name, nm.age)`, "John 25\n"},
		{"option order", `[tok, mat] = regexp('x12 y345', '([a-z])(\d+)', 'tokens', 'match'); printf("%s %s\n", mat{2}, tok{2}{2})`, "y345 345\n"},
		{"all outputs", `[s, e, te, m, t, nm, sp] = regexp('one two', '\w+'); printf("%d %d %d %d %s %s %d %d\n", s, e, m{:}, numel(sp), isstruct(nm))`,
			"1 5 3 7 one two 3 1\n"},
		{"token extents", `[tok, te] = regexp('ab12', '([a-z]+)(\d+)', 'tokens', 'tokenExtents'); disp(te{1})`, "   1   2\n   3   4\n"},
		{"split", `p = regexp('a1b22c333', '\d+', 'split'); printf("%d %s%s%s\n", numel(p), p{1:3})`, "4 abc\n"},
		{"anchors", `printf("%d %d\n", isempty(regexp('abc', '^b')), regexp('abc', 'c$'))`, "1 3\n"},
		{"lineanchors", `disp(regexp("a\nb", '^b', 'lineanchors'))`, "3\n"},
		{"dot newline", `printf("%d %d\n", numel(regexp("a\nb", 'a.b', 'match')), numel(regexp("a\nb", 'a.b', 'match', 'dotexceptnewline')))`, "1 0\n"},
		{"posix class", `disp(regexp('a1 b', '[[:digit:][:space:]]'))`, "   2   3\n"},
		{"word anchors", `disp(regexp('one two', '\<t')); disp(regexp('one two', 'e\>'))`, "5\n3\n"},
		{"emptymatch", `printf("%d %d\n", numel(regexp('abc', 'x*', 'match')), numel(regexp('abc', 'x*', 'match', 'emptymatch')))`, "0 4\n"},
		{"freespacing", `m = regexp('x=1', 'x = \d # digit', 'match', 'freespacing'); disp(m{1})`, "x=1\n"},
		{"cell input", `m = regexp({'a1', 'b22'}, '\d+', 'match'); printf("%s %s %s\n", class(m), m{1}{1}, m{2}{1})`, "cell 1 22\n"},
		{"lookahead", `m = regexp('foobar foobaz', 'foo(?=baz)'); disp(m)`, "8\n"},
		{"negative lookahead", `m = regexp('foobar foobaz', 'foo(?!bar)'); disp(m)`, "8\n"},
		{"lookbehind", `m = regexp('price: $42, cost: 17', '(?<=\$)\d+', 'match'); disp(m{1})`, "42\n"},
		{"negative lookbehind", `m = regexp('a1 b2', '(?<!a)\d', 'match'); disp(m{1})`, "2\n"},
		{"backreference", `m = regexp('abab cdcd xyz', '(\w\w)\1', 'match'); printf("%s %s\n", m{:})`, "abab cdcd\n"},
		{"named backreference", `m = regexp('aa bc dd', '(?<c>\w)\k<c>', 'match'); printf("%s %s\n", m{:})`, "aa dd\n"},
		{"atomic possessive", `printf("%d %d\n", isempty(regexp('aaa', '(?>a+)a')), isempty(regexp('aaa', 'a++a')))`, "1 1\n"},
		{"bad pattern", `try, regexp('a', '(a'), catch e, disp(strncmp(e.message, 'regexp: ', 8)), end`, "1\n"},
		{"unknown option", `try, regexp('a', 'a', 'bogus'), catch e, disp(e.message), end`, "regexp: unrecognized option\n"},
	})
}

func TestStrRegexprep(t *testing.T) {
	strRun(t, []strCase{
		{"backrefs", `disp(regexprep('abc', '(.)', '$1$1')); disp(regexprep('hello world', '(\w+) (\w+)', '$2 $1'))`, "aabbcc\nworld hello\n"},
		{"once", `disp(regexprep('aaa', 'a', 'b', 'once'))`, "baa\n"},
		{"ignorecase", `disp(regexprep('abc', 'B', 'x', 'ignorecase'))`, "axc\n"},
		{"delete", `disp(regexprep('a1b2', '\d', ''))`, "ab\n"},
		{"no match", `disp(regexprep('x', 'y', 'z'))`, "x\n"},
		{"alternation anchors", `printf("[%s]\n", regexprep('  trim  ', '^\s+|\s+$', ''))`, "[trim]\n"},
		{"cell", `c = regexprep({'ab', 'cb'}, 'b', 'x'); printf("%s %s\n", c{:})`, "ax cx\n"},
		{"cell patterns", `disp(regexprep('abc', {'a', 'b'}, {'1', '2'}))`, "12c\n"},
		{"escapes", `disp(double(regexprep('a.b', '\.', '\n'))); disp(regexprep('cost', 'cost', '\$5'))`, "   97   10   98\n$5\n"},
		{"whole match", `disp(regexprep('ab', '\w', '<$0>'))`, "<a><b>\n"},
		{"lookbehind", `disp(regexprep('abc', '(?<=a)b', 'X'))`, "aXc\n"},
		{"number as string", `x = regexprep(65, 'A', 'b'); disp(x)`, "warning: implicit conversion from scalar to sq_string\nb\n"},
	})
}
