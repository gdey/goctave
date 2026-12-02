package builtin_test

import "testing"

// TestStrOctave11Forms pins behaviours taken from the Octave 11.3 goldens
// of the conformance corpus (builtins2/*_forms, errors2/*).
func TestStrOctave11Forms(t *testing.T) {
	strRun(t, []strCase{
		{"strchr", `disp(strchr('hello', 'l')); [i, j] = strchr('hello', 'lo'); disp([i; j])`, "   3   4\n   1   1   1\n   3   4   5\n"},
		{"index char matrix", `disp(index(['abc'; 'cab'], 'a'))`, "   1\n   2\n"},
		{"index errors", `try, index(5, 'a'), catch e, disp(e.message), end; try, index('abc', 5), catch e, disp(e.message), end`,
			"index: S must be a string, string array, or cellstr\nstrfind: PATTERN must be a string or cell array of strings\n"},
		{"isgraph isprint isascii", `disp(isgraph('a b')); disp(isprint('a b')); disp(isascii('a'))`, "  1  0  1\n  1  1  1\n1\n"},
		{"class predicates on numbers", `disp(islower('ABC' + 32)); disp(isdigit(5)); disp(isdigit({}))`, "  1  1  1\n0\n{}(0x0)\n"},
		{"upper usage", `try, upper('a', 'b'), catch e, disp(e.message), end`, "Invalid call to upper.  Correct usage is:\n\n -- Y = upper (S)\n -- Y = toupper (S)\n"},
		{"upper struct", `try, upper(struct('a', 'b')), catch e, disp(e.message), end`, "toupper: not defined for scalar struct\n"},
		{"upper invalid utf8", `x = double(upper(char(224))); disp(x)`, "warning: UMAP: Possible multi-byte error.\n224\n"},
		{"strtrim keeps NUL", `disp(double(strtrim(['a' char(0) ' ']))); disp(double(deblank(['a' char(0) ' '])))`, "   97    0\n97\n"},
		{"strcat numbers", `disp(double(strcat('a', 1))); disp(size(strcat('', ''))); disp(double(strcat("a\t", 'b')))`,
			"   97    1\n   1   0\n   97    9   98\n"},
		{"strcat cell sizes", `try, strcat({'a', 'b'}, {'c'; 'd'}), catch e, disp(e.message), end`, "strcat: arguments must be the same size, or be scalars\n"},
		{"strvcat no args", `disp(size(strvcat()))`, "   0   0\n"},
		{"strtok forms", `try, strtok(['ab'; 'cd']), catch e, disp(e.message), end; try, strtok('a b', ' ', 3), catch e, disp(e.message), end`,
			"strtok: STR cannot be a 2-D character array\nstrtok: function called with too many inputs\n"},
		{"strfind cell pattern", `c = strfind('abc', {'a', 'c'}); printf("%d ", c{:}); disp(size(strfind('', '')))`, "1 3    0   0\n"},
		{"strrep forms", `c = strrep('abc', {'a'}, 'b'); disp(c{1}); disp(strrep(['ab'; 'cb'], 'b', 'X'))`, "bbc\naX\ncX\n"},
		{"strrep errors", `try, strrep('abc', 'a', 5), catch e, disp(e.message), end; try, strrep({'a', 1}, 'a', 'b'), catch e, disp(e.message), end`,
			"strrep: PTN and REP arguments must be strings or cell arrays of strings\nstrrep: each element of S must be a string\n"},
		{"strncmp fraction", `disp(strncmp('abc', 'abd', 2.5))`, "1\n"},
		{"strcmp char matrix with cell", `disp(strcmp(['ab'; 'cd'], {'ab'; 'cd'}))`, "  1\n  1\n"},
		{"ostrsplit empty", `disp(size(ostrsplit('', ':')))`, "   0   0\n"},
		{"validatestring multiple", `try, validatestring('a', {'apple', 'apricot'}), catch e, disp(e.message), end`,
			"validatestring: 'a' matches multiple possible values:\n'apple', 'apricot'\n"},
		{"validatestring names", `try, validatestring('x', {'apple'}, 'myfn', 'ARG', 2), catch e, disp(e.message), end`,
			"myfn: 'x' (variable ARG, argument #2) does not match any of\n'apple'\n"},
		{"validatestring empty", `try, validatestring('', {'apple'}), catch e, disp(e.message), end`, "validatestring: STR must be a single character string\n"},
		{"mat2str forms", `disp(mat2str([])); disp(mat2str(int8([1 2]))); disp(mat2str(int8([1 2]), 'class')); disp(mat2str(single(pi))); disp(mat2str([1 2; 3 4], 'class')); disp(mat2str(true, 'class')); disp(mat2str(pi, [4 2]))`,
			"[]\n[1 2]\nint8([1 2])\n3.14159274101257\ndouble([1 2;3 4])\nlogical(true)\n3.142\n"},
		{"mat2str 3-D", `try, mat2str(ones(2, 2, 2)), catch e, disp(e.message), end`, "mat2str: X must be 2-D array\n"},
		{"int2str forms", `disp(int2str('a')); disp(int2str(3 + 4i)); disp(int2str(2.5))`, "a\n3\n3\n"},
		{"str2double forms", `disp(str2double('--5')); disp(str2double('1d3')); disp(str2double('infinity')); disp(str2double([1 2 3])); disp(size(str2double({})))`,
			"5\nNaN\nInf\nNaN\n   0   0\n"},
		{"str2num string result", `[v, ok] = str2num('''text'''); disp(isempty(v)); disp(ok)`, "1\n0\n"},
		{"dec2bin forms", `disp(dec2bin(-3)); disp(dec2bin(1.5)); disp(dec2bin({1, 2})); disp(size(bin2dec(''))); disp(hex2dec('1 F'))`,
			"11111101\n1\n01\n10\n   0   1\n31\n"},
		{"dec2bin empty", `try, dec2bin([]), catch e, disp(e.message), end`, "str(_,1): out of bound 0 (dimensions are 0x0)\n"},
		{"iskeyword", `printf("%d ", iskeyword('for'), iskeyword('sin'), iskeyword('endif'), iskeyword(5), numel(iskeyword()) > 30)`, "1 0 1 0 1 "},
		{"bin2dec error", `try, bin2dec(5), catch e, disp(e.message), end`, "base2dec: STR must be a string or cellstring\n"},
	})
}

// TestStrRegexpOctave11 pins the regexp output shapes of Octave 11.3.
func TestStrRegexpOctave11(t *testing.T) {
	strRun(t, []strCase{
		{"names per match", `nm = regexp('a1 b2 c3', '(?<letter>[a-z])(?<digit>\d)', 'names'); disp(size(nm)); printf("%s%s ", nm(2).letter, nm(3).digit); disp(class(nm))`,
			"   1   3\nb3 struct\n"},
		{"names no match", `nm = regexp('xyz', '(?<letter>[a-c])', 'names'); disp(size(nm)); disp(fieldnames(nm))`, "   0   0\n{\n  [1,1] = letter\n}\n"},
		{"names once", `nm = regexp('k1=v1,k2=v2', '(?<k>\w+)=(?<v>\w+)', 'names', 'once'); printf("%s %s\n", nm.k, nm.v)`, "k1 v1\n"},
		{"unset tokens dropped", `t = regexp('abc', '(x)?(a)', 'tokens'); printf("%d %s\n", numel(t{1}), t{1}{1}); w = regexp('abc', '(x)?abc', 'tokens'); disp(size(w{1}))`,
			"1 a\n   1   0\n"},
		{"tokens once is a column", `t = regexp('ab12', '([a-z]+)(\d+)', 'tokens', 'once'); disp(size(t)); disp(size(regexp('ab', 'x', 'tokens', 'once')))`, "   2   1\n   0   0\n"},
		{"token extents without groups", `[te, m] = regexp('ab12', '\d+', 'tokenExtents', 'match'); disp(size(te{1}))`, "   0   2\n"},
		{"backslash b is a backspace", `disp(size(regexp('one two', '\bt', 'start'))); disp(regexp('one two', '\<t', 'start'))`, "   1   0\n5\n"},
		{"numeric pattern", `x = regexp('a', 5); disp(size(x))`, "warning: implicit conversion from scalar to sq_string\n   1   0\n"},
		{"paren error", `try, regexp('abc', '('), catch e, disp(e.message), end`, "regexp: missing closing parenthesis at position 1 of expression\n"},
		{"regexprep token numbering", `disp(regexprep('hello big', '(^|\s)(\w)', '$1<$2>')); disp(regexprep('abc', 'b', '$0$0'))`, "h<>ello <b>ig\nabbc\n"},
		{"regexprep usage", `try, regexprep('abc', 'b'), catch e, disp(e.message), end`,
			"Invalid call to regexprep.  Correct usage is:\n\n -- OUTSTR = regexprep (STRING, PAT, REPSTR)\n -- OUTSTR = regexprep (STRING, PAT, REPSTR, \"OPT1\", ...)\n"},
	})
}
