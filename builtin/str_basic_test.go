package builtin_test

import (
	"context"
	"strings"
	"testing"
)

// strOut runs src in a fresh interpreter and returns what it printed; an
// uncaught error is appended as "error: ...".
func strOut(t *testing.T, src string) string {
	t.Helper()
	in, out := newInterp()
	if err := in.EvalString(context.Background(), "test", src); err != nil {
		out.WriteString(err.Error() + "\n")
	}
	return out.String()
}

// strCase is one snippet with its exact expected output.
type strCase struct{ name, src, want string }

func strRun(t *testing.T, cases []strCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := strOut(t, tc.src); got != tc.want {
				t.Errorf("src: %s\n got: %q\nwant: %q", tc.src, got, tc.want)
			}
		})
	}
}

func TestStrCaseAndTrim(t *testing.T) {
	strRun(t, []strCase{
		{"upper", `disp(upper('Hello World 123'))`, "HELLO WORLD 123\n"},
		{"lower cell", `c = lower({'AB', 'Cd'}); printf("%s %s %s\n", c{:}, class(c))`, "ab cd cell\n"},
		{"toupper numeric", `disp(toupper(5))`, "5\n"},
		{"upper matrix", `x = upper(['ab'; 'cd']); disp(x); disp(size(x))`, "AB\nCD\n   2   2\n"},
		{"strtrim", `printf("[%s]\n", strtrim("  a b \t\n"))`, "[a b]\n"},
		{"strtrim cell", `c = strtrim({' a ', 'b  '}); printf("[%s][%s]\n", c{:})`, "[a][b]\n"},
		{"strtrim matrix", `disp(strtrim(['  a '; ' bb ']))`, " a\nbb\n"},
		{"strtrim error", `try, strtrim(5), catch e, disp(e.message), end`, "strtrim: S argument must be a string or cellstring\n"},
		{"strtrim blank", `disp(isempty(strtrim('   ')))`, "1\n"},
		{"deblank", `printf("[%s]\n", deblank('  ab  '))`, "[  ab]\n"},
		{"deblank cell", `c = deblank({'a  ', ' b '}); printf("[%s][%s]\n", c{:})`, "[a][ b]\n"},
		{"blanks", `printf("[%s] %d\n", blanks(3), length(blanks(0)))`, "[   ] 0\n"},
		{"blanks error", `try, blanks(-1), catch e, disp(e.message), end`, "blanks: N must be a non-negative integer\n"},
		{"substr", `disp(substr('hello', 2, 3))`, "ell\n"},
		{"strjust", `disp(['[' strjust('a  ', 'right') ']'])`, "[  a]\n"},
		{"isstring", `disp(isstring('a'))`, "0\n"},
	})
}

func TestStrConcat(t *testing.T) {
	strRun(t, []strCase{
		{"strcat strips char", `printf("[%s]\n", strcat('a ', 'b ', 'c'))`, "[abc]\n"},
		{"strcat keeps leading", `printf("[%s]\n", strcat('|', ' x', '|'))`, "[| x|]\n"},
		{"strcat cell", `y = strcat({'a '}, 'b'); printf("[%s] %s\n", y{1}, class(y))`, "[a b] cell\n"},
		{"strcat cell broadcast", `c = strcat('x', {'a', 'b'}, '!'); printf("%s %s\n", c{:})`, "xa! xb!\n"},
		{"strcat matrix", `disp(strcat(['a '; 'bb'], 'c'))`, "ac \nbbc\n"},
		{"cstrcat", `printf("[%s]\n", cstrcat('a ', 'b'))`, "[a b]\n"},
		{"cstrcat error", `try, cstrcat('a', 1), catch e, disp(e.message), end`, "cstrcat: arguments must be character strings\n"},
		{"strvcat", `x = strvcat('a', '', 'bc'); disp(size(x))`, "   2   2\n"},
		{"merge", `disp(merge([true false true], [1 2 3], [7 8 9])); disp(ifelse(false, 1, 2))`, "   1   8   3\n2\n"},
		{"merge error", `try, merge(1, 2, 3), catch e, disp(e.message), end`, "merge: first argument must be logical\n"},
		{"validatestring", `disp(validatestring('app', {'apple', 'banana'}))`, "apple\n"},
		{"validatestring prefix", `disp(validatestring('r', {'red', 'redder'}))`, "red\n"},
		{"validatestring none", `try, validatestring('x', {'red', 'green'}), catch e, disp(e.message), end`,
			"validatestring: 'x' does not match any of\n'red', 'green'\n"},
	})
}

func TestStrPredicates(t *testing.T) {
	strRun(t, []strCase{
		{"isspace", `disp(isspace("a b\tc"))`, "  0  1  0  1  0\n"},
		{"isalpha", `disp(isalpha('a1B')); disp(isletter('a1'))`, "  1  0  1\n  1  0\n"},
		{"isdigit", `disp(isdigit('a1b2'))`, "  0  1  0  1\n"},
		{"case", `disp(isupper('aBc')); disp(islower('aBc'))`, "  0  1  0\n  1  0  1\n"},
		{"isalnum ispunct", `disp(isalnum('a_1')); disp(ispunct('a,b!'))`, "  1  0  1\n  0  1  0  1\n"},
		{"isxdigit iscntrl", `disp(isxdigit('fg9')); disp(iscntrl("a\n"))`, "  1  0  1\n  0  1\n"},
		{"numeric", `disp(isalpha(65)); disp(isalpha(true)); disp(class(isdigit('1')))`, "1\n0\nlogical\n"},
		{"cell", `c = isdigit({'a1', '2'}); disp(class(c)); disp(c{1})`, "cell\n  0  1\n"},
	})
}

func TestStrCompare(t *testing.T) {
	strRun(t, []strCase{
		{"strcmp", `printf("%d %d %d %d\n", strcmp('abc', 'abc'), strcmp('abc', 'ABC'), strcmp('a', 5), strcmp('', ''))`, "1 0 0 1\n"},
		{"strcmp cell", `disp(strcmp({'a', 'b', 'a'}, 'a')); disp(strcmp('b', {'a'; 'b'})')`, "  1  0  1\n  0  1\n"},
		{"strcmp cells", `disp(strcmp({'a', 'b'}, {'a', 'c'})); disp(strcmp({'a', 1}, 'a'))`, "  1  0\n  1  0\n"},
		{"strcmp shape", `disp(strcmp('ab', ['a'; 'b']))`, "0\n"},
		{"strcmpi", `printf("%d %d\n", strcmpi('OcTaVe', 'octave'), strcmpi('a', 'b'))`, "1 0\n"},
		{"strncmp", `printf("%d %d %d\n", strncmp('hello', 'help', 3), strncmp('hello', 'help', 4), strncmp('ab', 'abc', 3))`, "1 0 0\n"},
		{"strncmp cell", `disp(strncmp({'abc', 'abd', 'xbc'}, 'ab', 2))`, "  1  1  0\n"},
		{"strncmpi", `disp(strncmpi('HELlo', 'help', 3))`, "1\n"},
		{"strncmp error", `try, strncmp('a', 'b', -1), catch e, disp(e.message), end`, "strncmp: N must be greater than or equal to 0\n"},
		{"strncmp zero", `disp(strncmp('a', 'b', 0))`, "1\n"},
		{"startsWith", `printf("%d %d\n", startsWith('hello', 'he'), startsWith('hello', 'lo'))`, "1 0\n"},
		{"startsWith cell", `disp(startsWith({'apple', 'bat'}, {'a', 'x'})); disp(endsWith('File.M', '.m', 'IgnoreCase', true))`, "  1  0\n1\n"},
		{"endsWith", `printf("%d %d\n", endsWith('hello', 'lo'), endsWith('hello', 'he'))`, "1 0\n"},
	})
}

func TestStrSearch(t *testing.T) {
	strRun(t, []strCase{
		{"strfind", `disp(strfind('abcabc', 'bc')); disp(strfind('aaa', 'aa'))`, "   2   5\n   1   2\n"},
		{"strfind none", `x = strfind('abc', 'x'); disp(size(x))`, "   0   0\n"},
		{"strfind overlaps", `disp(strfind('aaaa', 'aa', 'overlaps', false))`, "   1   3\n"},
		{"strfind cell", `r = strfind({'abc', 'bcd'}, 'bc'); printf("%s %d %d\n", class(r), r{1}, r{2})`, "cell 2 1\n"},
		{"strfind error", `try, strfind(1, 'a'), catch e, disp(e.message), end`, "strfind: first argument must be a string or cell array of strings\n"},
		{"index", `printf("%d %d %d\n", index('abcabc', 'b'), rindex('abcabc', 'b'), index('abc', 'x'))`, "2 5 0\n"},
		{"strrep", `disp(strrep('hello world', 'o', '0')); disp(strrep('aaa', 'a', 'bb')); disp(strrep('abcabc', 'bc', ''))`, "hell0 w0rld\nbbbbbb\naa\n"},
		{"strrep cell", `c = strrep({'aa', 'ba'}, 'a', 'x'); printf("%s %s\n", c{:})`, "xx bx\n"},
		{"strrep error", `try, strrep(1, 'a', 'b'), catch e, disp(e.message), end`,
			"strrep: S must be a string or cell array of strings\n"},
		{"strrep overlapping", `disp(strrep('aaa', 'aa', 'b'))`, "bb\n"},
		{"strsplit", `c = strsplit('a,b,c', ','); printf("%d %d:", size(c)); printf("%s|", c{:}); printf("\n")`, "1 3:a|b|c|\n"},
		{"strsplit default", `c = strsplit('one two  three'); disp(numel(c))`, "3\n"},
		{"strsplit collapse", `disp(numel(strsplit('a,,b', ','))); disp(numel(strsplit('a,,b', ',', 'CollapseDelimiters', false)))`, "2\n3\n"},
		{"strsplit multi", `c = strsplit('a,b;c', {',', ';'}); printf("%s|", c{:}); printf("\n")`, "a|b|c|\n"},
		{"strsplit escapes", `c = strsplit("a\tb", '\t'); disp(numel(c))`, "2\n"},
		{"strsplit regex", `c = strsplit('a1b22c', '\d+', 'DelimiterType', 'RegularExpression'); printf("%s|", c{:}); printf("\n")`, "a|b|c|\n"},
		{"strsplit matches", `[c, m] = strsplit('a-b+c', {'-', '+'}); printf("%s", m{:}); printf("\n")`, "-+\n"},
		{"ostrsplit", `c = ostrsplit('a:b;c', ':;'); printf("%s|", c{:}); printf("\n")`, "a|b|c|\n"},
		{"strjoin", `disp(strjoin({'a', 'b', 'c'}, '-')); disp(strjoin({'x', 'y'})); disp(double(strjoin({'a', 'b'}, '\n')))`, "a-b-c\nx y\n   97   10   98\n"},
		{"strjoin error", `try, strjoin({1, 2}), catch e, disp(e.message), end`, "Invalid call to strjoin.  Correct usage is:\n\n -- STR = strjoin (CSTR)\n -- STR = strjoin (CSTR, DELIMITER)\n"},
		{"strtok", `[t, r] = strtok('hello world'); printf("[%s][%s]\n", t, r)`, "[hello][ world]\n"},
		{"strtok delim", `[t, r] = strtok('a,b,c', ','); printf("[%s][%s]\n", t, r); printf("[%s]\n", strtok('  lead'))`, "[a][,b,c]\n[lead]\n"},
		{"strtok cell", `[t, r] = strtok({'a b', 'c d'}); printf("%s%s|%s%s\n", t{:}, r{:})`, "ac| b d\n"},
		{"regexptranslate", `disp(regexptranslate('escape', 'a.b*')); disp(regexptranslate('wildcard', '*.m'))`, "a\\.b\\*\n.*\\.m\n"},
		{"do_string_escapes", `x = do_string_escapes('a\nb\x41\101'); disp(double(x))`, "   97   10   98   65   65\n"},
		{"undo_string_escapes", `disp(undo_string_escapes("a\nb\t\\"))`, "a\\nb\\t\\\\\n"},
	})
}

func TestStrConvert(t *testing.T) {
	strRun(t, []strCase{
		{"num2str", `disp(num2str(pi)); disp(num2str(42)); disp(num2str('abc')); disp(num2str(3.14159, '%8.3f'))`, "3.1416\n42\nabc\n3.142\n"},
		{"num2str matrix", `m = num2str([1 2; 3 4]); disp(size(m)); disp(m)`, "   2   4\n1  2\n3  4\n"},
		{"mat2str", `disp(mat2str([1 2; 3 4])); disp(mat2str(pi, 4)); disp(mat2str([true false])); disp(class(mat2str(1)))`,
			"[1 2;3 4]\n3.142\n[true false]\nchar\n"},
		{"mat2str char", `try, mat2str('abc'), catch e, disp(e.message), end`, "Invalid call to mat2str.  Correct usage is:\n\n -- S = mat2str (X)\n -- S = mat2str (X, N)\n -- S = mat2str (X, [N1, N2])\n -- S = mat2str (..., \"class\")\n"},
		{"int2str", `disp(int2str(2.7)); disp(int2str(-2.7)); disp(int2str([1.2 2.8])); disp(int2str(2.5))`, "3\n-3\n1  3\n3\n"},
		{"str2num", `disp(str2num('[1 2 3] * 2')); [v, ok] = str2num('1 +'); printf("%d %d\n", isempty(v), ok)`, "   2   4   6\n1 0\n"},
		{"str2num state", `[v, ok] = str2num('2 * 21'); printf("%d %d\n", v, ok)`, "42 1\n"},
		{"str2double", `printf("%g %g %g %g %g\n", str2double('3.14'), str2double('1e3'), str2double('  12  '), str2double('-.5'), str2double('+7.'))`,
			"3.14 1000 12 -0.5 7\n"},
		{"str2double bad", `printf("%d %d %d %d %d\n", isnan(str2double('abc')), isnan(str2double('')), isnan(str2double('12abc')), isnan(str2double('1 2')), isnan(str2double({1})))`,
			"1 1 1 1 1\n"},
		{"str2double inf", `printf("%g %g %d\n", str2double('Inf'), str2double('-inf'), isnan(str2double('NaN')))`, "Inf -Inf 1\n"},
		{"str2double complex", `z = str2double('1+2i'); printf("%g %g\n", real(z), imag(z)); z = str2double('-3.5e1 - i*2'); printf("%g %g\n", real(z), imag(z)); z = str2double('j'); printf("%g %g\n", real(z), imag(z))`,
			"1 2\n-35 -2\n0 1\n"},
		{"str2double cell", `v = str2double({'1', 'x'; '2.5', '4'}); disp(size(v)); printf("%g ", v); printf("\n")`, "   2   2\n1 2.5 NaN 4 \n"},
		{"str2double matrix", `v = str2double(['12'; '3 ']); disp(v')`, "   12    3\n"},
		// UNVERIFIED: Octave's documentation lists str2double("1,222.5") == 1222.5.
		{"str2double commas", `printf("%g\n", str2double('1,222.5'))`, "1222.5\n"},
	})
}

func TestStrBase(t *testing.T) {
	strRun(t, []strCase{
		{"dec2bin", `disp(dec2bin(5)); disp(dec2bin(5, 8)); disp(dec2bin(0)); disp(class(dec2bin(5)))`, "101\n00000101\n0\nchar\n"},
		{"dec2bin vector", `disp(dec2bin([1 2 3]))`, "01\n10\n11\n"},
		{"dec2hex", `disp(dec2hex(255)); disp(dec2hex(255, 4))`, "FF\n00FF\n"},
		{"dec2base", `disp(dec2base(10, 3)); disp(dec2base(5, 'ab')); disp(dec2base(255, 16, 3))`, "101\nbab\n0FF\n"},
		{"dec2bin negative", `disp(dec2bin(-1)); disp(dec2hex(-1)); disp(dec2base(-1, 2))`, "11111111\nFF\n1\n"},
		{"dec2base error", `try, dec2bin('a'), catch e, disp(e.message), end`, "dec2base: input must be real numbers\n"},
		{"bin2dec", `printf("%d %d\n", bin2dec('101'), bin2dec('1000 0001'))`, "5 129\n"},
		{"bin2dec cell", `disp(bin2dec({'11', '101'})')`, "   3   5\n"},
		{"hex2dec", `printf("%d %d %d\n", hex2dec('FF'), hex2dec('ff'), hex2dec('7FFF'))`, "255 255 32767\n"},
		{"base2dec", `printf("%d %d %d\n", base2dec('101', 3), base2dec('yyyzx', 'xyz'), isnan(base2dec('12', 2)))`, "10 123 1\n"},
		{"base2dec matrix", `disp(base2dec(['11'; '20'], 3)')`, "   4   6\n"},
	})
}

func TestStrSscanf(t *testing.T) {
	strRun(t, []strCase{
		{"ints", `x = sscanf('3 4 5', '%d'); disp(size(x)); disp(x')`, "   3   1\n   3   4   5\n"},
		{"floats literal", `disp(sscanf('1.5,2.5,-3e1', '%f,')')`, "    1.5000    2.5000  -30.0000\n"},
		{"count pos", `[v, n, msg, pos] = sscanf('12 34', '%d'); printf("%d %d %d %d %d\n", v, n, isempty(msg), pos)`, "12 34 2 1 6\n"},
		{"failure", `[v, n, msg] = sscanf('12 abc', '%d'); printf("%d %d [%s]\n", v, n, msg)`, "12 1 [sscanf: format failed to match]\n"},
		{"string", `x = sscanf('hello world', '%s'); printf("%s %s\n", x, class(x))`, "helloworld char\n"},
		{"mixed", `disp(sscanf('ab 12', '%s %d')')`, "   97   98   12\n"},
		{"size", `disp(sscanf('10 20 30 40', '%d', [2 2])); disp(sscanf('1 2 3', '%d', 2)')`, "   10   30\n   20   40\n   1   2\n"},
		{"size inf", `disp(sscanf('1 2 3 4 5', '%d', [2 Inf]))`, "   1   3   5\n   2   4   0\n"},
		{"hex", `printf("%d %d\n", sscanf('ff', '%x'), sscanf('0x1F', '%i'))`, "255 31\n"},
		{"skip", `disp(sscanf('1 2 3 4', '%*d %d')')`, "   2   4\n"},
		{"chars", `x = sscanf('abc', '%c'); printf("%s %d\n", x, numel(x))`, "abc 3\n"},
		{"C form", `[a, b, n] = sscanf('x 12', '%s %d', 'C'); printf("%s %d %d\n", a, b, n)`, "x 12 2\n"},
		{"empty", `x = sscanf('abc', '%d'); disp(isempty(x))`, "1\n"},
		{"date", `disp(sscanf('2024-01-15', '%d-%d-%d')')`, "   2024      1     15\n"},
	})
}

func TestStrDatestr(t *testing.T) {
	strRun(t, []strCase{
		{"datenum", `disp(datestr(738000.5))`, "28-Jul-2020 12:00:00\n"},
		{"date only", `disp(datestr(738000))`, "28-Jul-2020\n"},
		{"datevec format", `disp(datestr([2024 1 15 10 30 0], 'yyyy-mm-dd HH:MM'))`, "2024-01-15 10:30\n"},
		{"numbered", `disp(datestr([2024 1 15 13 5 9], 31)); disp(datestr([2024 1 15 13 5 9], 'HH:MM PM'))`, "2024-01-15 13:05:09\n 1:05 PM\n"},
		{"names", `disp(datestr([2024 2 29], 'dddd mmmm dd'))`, "Thursday February 29\n"},
	})
}

func TestStrNotImplemented(t *testing.T) {
	for _, name := range []string{"strread", "textscan"} {
		got := strOut(t, "try, "+name+"('a'), catch e, disp(e.message), end")
		if !strings.Contains(got, name+": not implemented") {
			t.Errorf("%s: got %q", name, got)
		}
	}
}
