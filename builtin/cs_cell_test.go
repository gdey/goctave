package builtin_test

import "testing"

func TestCsCellfun(t *testing.T) {
	const tooMany = "cellfun: all values must be scalars when UniformOutput = true"
	csRunCases(t, []csCase{
		{"handle", "printf('%d ', cellfun(@numel, {[1 2 3], 'ab', [], {1, 2}}));", "3 2 0 2 "},
		{"anonymous", "printf('%d ', cellfun(@(x) x * 2, {1, 2, 3}));", "2 4 6 "},
		{"name string", "printf('%d ', cellfun('ischar', {1, 'a'}));", "0 1 "},
		{"legacy isempty", "r = cellfun('isempty', {1, [], ''}); printf('%d ', r); disp(class(r));", "0 1 1 logical\n"},
		{"legacy length", "printf('%d ', cellfun('length', {zeros(2, 5), [], 'abc'}));", "5 0 3 "},
		{"legacy numel ndims", "printf('%d ', cellfun('numel', {zeros(2, 5)}), cellfun('prodofsize', {zeros(2, 5)}), cellfun('ndims', {zeros(2, 5, 3)}));", "10 10 3 "},
		{"legacy size", "printf('%d ', cellfun('size', {zeros(2, 3), 1}, 2));", "3 1 "},
		{"legacy isclass", "printf('%d ', cellfun('isclass', {zeros(2, 3), 'a'}, 'char'));", "0 1 "},
		{"legacy isreal", "printf('%d ', cellfun('isreal', {1, 1i}));", "1 0 "},
		{"shape kept", "printf('%d ', size(cellfun(@numel, {1, 2; 3, 4; 5, 6})));", "3 2 "},
		{"two cells", "r = cellfun(@(x, y) [x y], {'a', 'b'}, {'c', 'd'}, 'UniformOutput', false); printf('%s ', r{:});", "ac bd "},
		{"option case and abbreviation", "r = cellfun(@(x) [x x], {1, 2}, 'uniformoutput', 0); s = cellfun(@(x) [x x], {1, 2}, 'Unif', false); printf('%d ', iscell(r), iscell(s), numel(s{2}));", "1 1 2 "},
		{"multiple outputs", "[a, b] = cellfun(@(v) deal(v(1), v(end)), {[3 1 2], [9 7]}); printf('%d ', a, b);", "3 9 2 7 "},
		{"multiple outputs non-uniform", "[a, b] = cellfun(@(v) deal(v, numel(v)), {[3 1 2], [9 7]}, 'UniformOutput', false); printf('%d ', iscell(a), b{:});", "1 3 2 "},
		{"empty cell", "r = cellfun(@numel, {}); printf('%d %d %s', size(r), class(r));", "0 0 double"},
		{"empty cell non-uniform", "r = cellfun(@numel, cell(0, 3), 'UniformOutput', false); printf('%d %d %s', size(r), class(r));", "0 3 cell"},
		{"class of result", "printf('%s ', class(cellfun(@(x) int8(x), {1, 2})), class(cellfun(@(x) x > 1, {1, 2})), class(cellfun(@(x) x, {'a'})), class(cellfun(@(x) single(x), {1})));", "int8 logical char single "},
		csErrCase("several char results", "cellfun(@(x) x, {'a', 'b'})", "cellfun: all values should be of the same type when UniformOutput = true"),
		{"complex result", "r = cellfun(@(x) x * 1i, {1, 2}); printf('%d ', iscomplex(r), r(2) == 2i, size(r));", "1 1 1 2 "},
		{"nargout zero statement", "cellfun(@(x) printf('<%d>', x), {1, 2});", "<1><2>"},
		{"nargout zero with value", "cellfun(@(x) x + 1, {1, 2}); printf('%d ', ans);", "2 3 "},
		{"error handler", "h = @(e, varargin) -e.index; printf('%d ', cellfun(@(x) error('boom'), {1, 2, 3}, 'ErrorHandler', h));", "-1 -2 -3 "},
		{"error handler struct", "function r = eh(e, x), printf('[%s|%s|%d|%d]', e.message, e.identifier, e.index, x); r = 0; end\ncellfun(@(x) error('my:id', 'boom %d', x), {7, 8}, 'ErrorHandler', @eh);", "[boom 7|my:id|1|7][boom 8|my:id|2|8]"},
		{"user function called with nargout 1", "function varargout = f(x), printf('%d', nargout); varargout{1} = x; end\nr = cellfun(@f, {1, 2});", "11"},
		csErrCase("non-uniform error", "cellfun(@(x) [x x], {1, 2})", tooMany),
		{"cell results are collected", "r = cellfun(@(x) {x}, {1, 2}); printf('%s %d %d', class(r), size(r));", "cell 1 2"},
		csErrCase("class mismatch", "cellfun(@(x) x, {1, true})", "cellfun: all values should be of the same type when UniformOutput = true"),
		{"single element is reused", "printf('%d ', cellfun(@(x, y) x + y, {1, 2}, {10}));", "11 12 "},
		csErrCase("size mismatch", "cellfun(@(x, y) x, {1, 2}, {1, 2, 3})", "cellfun: dimensions mismatch"),
		csErrCase("bad option", "cellfun(@(x) x, {1, 2}, 'Foo', 1)", "cellfun: unrecognized parameter Foo"),
		csErrCase("not a cell", "cellfun(@(x) x, 3)", "cellfun: C must be a cell array"),
		csErrCase("too few args", "cellfun(@numel)", "Invalid call to cellfun.  Correct usage is:\n\n -- A = cellfun (@FCN, C)\n -- A = cellfun (\"FCN\", C)\n -- A = cellfun (FCN, C)\n -- A = cellfun (FCN, C1, C2, ...)\n -- [A1, A2, ...] = cellfun (...)\n -- A = cellfun (..., \"UniformOutput\", VAL)\n -- A = cellfun (..., \"ErrorHandler\", ERRFCN)\n -- A = cellfun ('isempty', C)\n -- A = cellfun ('islogical', C)\n -- A = cellfun ('isnumeric', C)\n -- A = cellfun ('isreal', C)\n -- A = cellfun ('length', C)\n -- A = cellfun ('numel', C)\n -- A = cellfun ('prodofsize', C)\n -- A = cellfun ('size', C, DIM)\n -- A = cellfun ('isclass', C, CLASS)"),
		csErrCase("error propagates", "cellfun(@(x) error('inner %d', x), {5})", "inner 5"),
		csErrCase("too few outputs", "[a, b] = cellfun(@(x) x, {1})", "cellfun: function returned fewer than nargout values"),
	})
}

func TestCsArrayfun(t *testing.T) {
	csRunCases(t, []csCase{
		{"numeric", "printf('%d ', arrayfun(@(x) x^2, [1 2; 3 4]));", "1 9 4 16 "},
		{"shape", "printf('%d ', size(arrayfun(@(x) x, zeros(2, 3))));", "2 3 "},
		{"two arrays", "printf('%d ', arrayfun(@(a, b) a + b, [1 2 3], [10 20 30]));", "11 22 33 "},
		{"non-uniform", "r = arrayfun(@(n) ones(1, n), 1:3, 'UniformOutput', false); printf('%d ', numel(r{1}), numel(r{3}));", "1 3 "},
		{"struct array", "s = struct('a', {1, 2, 3}); printf('%d ', arrayfun(@(e) e.a * 2, s));", "2 4 6 "},
		{"char", "r = arrayfun(@(ch) ch + 1, 'abc'); printf('%d ', r); r = arrayfun(@(ch) ch, 'abc'); disp(class(r));", "98 99 100 char\n"},
		{"cell elements are 1x1 cells", "r = arrayfun(@(c) class(c), {1, 'a'}, 'UniformOutput', false); printf('%s ', r{:});", "cell cell "},
		{"logical and int", "printf('%s ', class(arrayfun(@(x) x, [true false])), class(arrayfun(@(x) x, int16([1 2]))));", "logical int16 "},
		{"int elements keep class", "r = arrayfun(@(x) class(x), int16([1 2]), 'UniformOutput', false); disp(r{1});", "int16\n"},
		{"empty", "r = arrayfun(@(x) x, []); printf('%d %d', size(r));", "0 0"},
		{"multiple outputs", "[a, b] = arrayfun(@(x) deal(x, -x), [1 2]); printf('%d ', a, b);", "1 2 -1 -2 "},
		{"error handler", "printf('%d ', arrayfun(@(x) error('bad'), [5 6], 'ErrorHandler', @(e, x) x + e.index));", "6 8 "},
		csErrCase("non-uniform error", "arrayfun(@(x) [x x], [1 2])",
			"arrayfun: all values must be scalars when UniformOutput = true"),
		csErrCase("size mismatch", "arrayfun(@(a, b) a, [1 2], [1 2 3])",
			"arrayfun: dimensions mismatch"),
	})
}

func TestCsStructfun(t *testing.T) {
	csRunCases(t, []csCase{
		{"uniform is a column", "s.a = 1; s.b = [1 2 3]; r = structfun(@numel, s); printf('%d ', r, size(r));", "1 3 2 1 "},
		{"non-uniform is a struct", "s.a = 1; s.b = [1 2 3]; r = structfun(@(x) x * 2, s, 'UniformOutput', false); printf('%d ', r.a, r.b, isstruct(r));", "2 2 4 6 1 "},
		{"statement form", "s.a = 1; s.b = 2; structfun(@(x) printf('<%d>', x), s);", "<1><2>"},
		csErrCase("not a struct", "structfun(@numel, 5)", "struct2cell: argument S must be a structure"),
	})
}

func TestCsCellConversions(t *testing.T) {
	csRunCases(t, []csCase{
		{"cell2mat scalars", "m = cell2mat({1 2; 3 4}); printf('%d ', m, size(m));", "1 3 2 4 2 2 "},
		{"cell2mat blocks", "m = cell2mat({[1 2], [3]; [4 5], [6]}); printf('%d ', m);", "1 4 2 5 3 6 "},
		{"cell2mat column blocks", "m = cell2mat({[1; 2], [3 4; 5 6]}); printf('%d ', m, size(m));", "1 2 3 5 4 6 2 3 "},
		{"cell2mat column-first layout", "m = cell2mat({[1 2; 3 4], [5; 6]; [7 8], 9}); printf('%d ', m);", "1 3 7 2 4 8 5 6 9 "},
		{"cell2mat char", "disp(cell2mat({'ab', 'cd'}));", "abcd\n"},
		{"cell2mat logical", "disp(class(cell2mat({true, false})));", "logical\n"},
		{"cell2mat empty", "m = cell2mat({}); printf('%d %d %s', size(m), class(m));", "0 0 double"},
		{"cell2mat single element", "disp(cell2mat({'abc'}));", "abc\n"},
		{"cell2mat of cells", "z = cell2mat({{1}, {2}}); printf('%s %d %d', class(z), size(z));", "cell 1 2"},
		csErrCase("cell2mat mixed", "cell2mat({1, 'a'})", "cell2mat: wrong type elements or mixed cells, structs, and matrices"),
		csErrCase("cell2mat not cell", "cell2mat(3)", "cell2mat: C must be a cell array"),
		csErrCase("cell2mat mismatch", "cell2mat({[1 2], [3; 4]})", "cat: dimension mismatch"),

		{"num2cell", "n = num2cell([1 2; 3 4]); printf('%d ', size(n), n{2, 1}, n{1, 2});", "2 2 3 2 "},
		{"num2cell class", "n = num2cell(int8([1 2])); disp(class(n{1})); n = num2cell('ab'); disp(n{2});", "int8\nb\n"},
		{"num2cell dim 1", "n = num2cell([1 2; 3 4], 1); printf('%d ', size(n), n{2}, size(n{2}));", "1 2 2 4 2 1 "},
		{"num2cell dim 2", "n = num2cell([1 2; 3 4], 2); printf('%d ', size(n), n{2}, size(n{2}));", "2 1 3 4 1 2 "},
		{"num2cell both dims", "n = num2cell([1 2; 3 4], [1 2]); printf('%d ', size(n), n{1});", "1 1 1 3 2 4 "},
		{"num2cell empty", "n = num2cell([]); printf('%d %d %s', size(n), class(n));", "0 0 cell"},

		{"mat2cell", "m = mat2cell([1 2 3 4; 5 6 7 8; 9 10 11 12], [1 2], [3 1]); printf('%d ', size(m), m{2, 1}, m{1, 2});", "2 2 5 9 6 10 7 11 4 "},
		{"mat2cell rows only", "m = mat2cell([1 2; 3 4; 5 6], [2 1]); printf('%d ', size(m), size(m{1}), m{2});", "2 1 2 2 5 6 "},
		{"mat2cell char", "m = mat2cell('hello', 1, [2 3]); printf('%s ', m{:});", "he llo "},
		csErrCase("mat2cell bad sum", "mat2cell([1 2 3 4], 1, [1 2])", "mat2cell: dimension vectors for dimension 2 don't add up (3 != 4)"),

		{"cell2struct column", "s = cell2struct({1; 'two'}, {'a'; 'b'}, 1); printf('%d %s %d %d', s.a, s.b, size(s));", "1 two 1 1"},
		{"cell2struct default dim", "s = cell2struct({1; 'two'}, {'a', 'b'}); printf('%d %s', s.a, s.b);", "1 two"},
		{"cell2struct dim 1 array", "s = cell2struct({1, 2; 'x', 'y'}, {'n', 's'}, 1); printf('%d %d %s %d', size(s), s(2).s, s(1).n);", "2 1 y 1"},
		{"cell2struct dim 2 array", "s = cell2struct({1, 'x'; 2, 'y'}, {'n', 's'}, 2); printf('%d %d %s %d', size(s), s(2).s, s(2).n);", "2 1 y 2"},
		csErrCase("cell2struct char matrix names", "cell2struct({1; 2}, ['ab '; 'xyz'], 1)", "cell2struct: FIELDS must be a cell array of strings or a scalar string"),
		{"cell2struct field order", "s = cell2struct({1; 2; 3}, {'z', 'a', 'm'}, 1); f = fieldnames(s); printf('%s', f{:});", "zam"},
		csErrCase("cell2struct count", "cell2struct({1; 2}, {'a'}, 1)", "cell2struct: number of FIELDS does not match dimension"),
		csErrCase("cell2struct not cell", "cell2struct(1, {'a'}, 1)", "cell2struct: argument CELL must be of type cell array"),

		{"struct2cell", "c = struct2cell(struct('a', 1, 'b', 'hi')); printf('%d %d %d %s', size(c), c{1}, c{2});", "2 1 1 hi"},
		{"struct2cell array", "c = struct2cell(struct('a', {1, 2, 3}, 'b', 0)); printf('%d ', size(c), c{1, 1, 2});", "2 1 3 2 "},
		{"struct2cell round trip", "s = struct('p', 1, 'q', {{2, 3}}); t = cell2struct(struct2cell(s), fieldnames(s), 1); disp(isequal(s, t));", "1\n"},
		csErrCase("struct2cell not struct", "struct2cell(1)", "struct2cell: argument S must be a structure"),
	})
}

// TestCsOctave11Forms pins behaviours taken from the Octave 11.3 goldens.
func TestCsOctave11Forms(t *testing.T) {
	csRunCases(t, []csCase{
		{"arrayfun reuses a single element", "printf('%d ', arrayfun(@(x, y) x * y, [1 2 3], 2));", "2 4 6 "},
		{"arrayfun collects 1x1 cells", "d = arrayfun(@(x) {x}, [1 2]); printf('%s %d %d', class(d), size(d));", "cell 1 2"},
		{"arrayfun char", "disp(arrayfun(@(c) upper(c), 'abc'));", "ABC\n"},
		{"arrayfun error identifier", "try, arrayfun(@(x) [x x], 1:2); catch err, disp(err.identifier); end", "Octave:invalid-fun-call\n"},
		{"structfun over a struct array", "p = structfun(@(x) x, struct('a', {1, 2})); printf('%d ', size(p), p);", "1 1 2 1 2 "},
		{"structfun non-uniform", "r = structfun(@(x) x * 2, struct('p', 1, 'q', 2), 'UniformOutput', false); printf('%d %d', r.p, r.q);", "2 4"},
		csErrCase("structfun non-scalar result", "structfun(@(x) [x x], struct('a', 1))", "cellfun: all values must be scalars when UniformOutput = true"),
		{"error handler fields", "c = cellfun(@(x) error('a:b', 'm'), {1}, 'ErrorHandler', @(s, varargin) fieldnames(s), 'UniformOutput', false); printf('%s ', c{1}{:});", "identifier message index "},
		csErrCase("legacy size arity", "cellfun('size', {1})", "cellfun: accelerated function 'size' must be called with exactly two arguments"),
		{"cell2mat mixed numeric classes", "x = cell2mat({int8(1), 2}); printf('%s %d %d', class(x), x);", "int8 1 2"},
		{"cell2mat empties", "printf('%d ', size(cell2mat(cell(0, 3))), cell2mat({[], 1}));", "0 3 1 "},
		csErrCase("cell2mat char rows of different length", "cell2mat({'a'; 'bc'})", "cat: dimension mismatch"),
		{"typecast empty", "printf('%d ', size(typecast(uint8([]), 'uint16')));", "0 0 "},
		csErrCase("nthargout too many", "nthargout(2, @(v) v, 5)", "nthargout: too many output arguments: 2"),
		csErrCase("cell2mat too many inputs", "cell2mat({1}, 2)", "cell2mat: function called with too many inputs"),
		csErrCase("num2cell usage", "num2cell()", "Invalid call to num2cell.  Correct usage is:\n\n -- C = num2cell (A)\n -- C = num2cell (A, DIM)"),
	})
}
