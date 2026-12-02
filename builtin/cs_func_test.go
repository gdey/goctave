package builtin_test

import "testing"

func TestCsFunctional(t *testing.T) {
	csRunCases(t, []csCase{
		{"functions simple", "f = functions(@numel); printf('%s|%s|%d|', f.function, f.type, isempty(f.file) && ischar(f.file)); n = fieldnames(f); printf('%s ', n{:});", "numel|simple|1|function type file "},
		{"functions anonymous", "f = functions(@(x) x + 1); printf('%s|%s', f.function, f.type);", "@(x) x + 1|anonymous"},
		csErrCase("functions non-handle", "functions(1)", "functions: FCN_HANDLE argument must be a valid function handle"),
		{"nargin of handles and names", "function r = f(a, b, varargin), r = 1; end\nfunction [a, b] = g(x), a = 1; b = 2; end\nprintf('%d ', nargin(@(x, y) x), nargin('f'), nargin(@g), nargout('g'), nargout(@f));", "2 -3 1 2 1 "},
		{"nthargout", "printf('%d ', nthargout(2, @size, zeros(3, 4)));", "4 "},
		{"nthargout vector", "x = nthargout([1 2], @size, zeros(3, 4)); printf('%d ', iscell(x), x{:});", "1 3 4 "},
		{"nthargout ntot", "printf('%d ', nthargout(2, 3, @size, zeros(3, 4, 5)));", "4 "},
		{"nthargout name", "printf('%d ', nthargout(1, 'size', zeros(3, 4)));", "3 4 "},
		csErrCase("nthargout bad index", "nthargout(0, @size, 1)", "nthargout: N and NTOT must be positive integers"),
		{"bsxfun operator", "r = bsxfun(@plus, [1 2 3], [10; 20]); printf('%d ', r, size(r));", "11 21 12 22 13 23 2 3 "},
		{"bsxfun general function", "r = bsxfun(@(a, b) a .* b + 1, [1 2 3], [10; 20]); printf('%d ', r);", "11 21 21 41 31 61 "},
		{"bsxfun same size", "printf('%d ', bsxfun(@minus, [5 6], [1 2]));", "4 4 "},
		{"bsxfun scalar", "printf('%d ', bsxfun(@(a, b) a - b, [5 6], 1));", "4 5 "},
		{"bsxfun comparison", "r = bsxfun(@gt, [1 5], [3; 0]); printf('%d ', r); disp(class(r));", "0 1 1 1 logical\n"},
		csErrCase("bsxfun mismatch", "bsxfun(@plus, [1 2 3], [1 2])", "bsxfun: dimensions of A and B must match"),
		{"isequaln", "printf('%d ', isequaln(NaN, NaN), isequaln([1 NaN], [1 NaN], [1 NaN]), isequaln(struct('a', NaN), struct('a', NaN)), isequaln({NaN, 'a'}, {NaN, 'b'}), isequaln(1, 2), isequaln([1 2], [1 2 3]), isequal(NaN, NaN));", "1 1 1 0 0 0 0 "},
		{"isequaln mixed classes", "printf('%d ', isequaln(1, int8(1)), isequaln('a', 97), isequaln(single(NaN), NaN));", "1 1 1 "},
		{"isa groups", "printf('%d ', isa(1, 'numeric'), isa(1, 'float'), isa(int8(1), 'integer'), isa(1, 'integer'), isa(single(1), 'float'), isa(true, 'numeric'), isa('a', 'char'));", "1 1 1 0 1 0 1 "},
		{"object predicates", "printf('%d ', ismethod(1, 'x'), isobject(struct()), isjava(1));", "0 0 0 "},
		csErrCase("inputParser", "p = inputParser()", "inputParser: classdef objects are not implemented"),
	})
}

func TestCsTypecast(t *testing.T) {
	csRunCases(t, []csCase{
		{"single to uint32", "x = typecast(single(1), 'uint32'); printf('%d %s', x, class(x));", "1065353216 uint32"},
		{"bytes to uint32", "printf('%d', typecast(uint8([1 0 0 0]), 'uint32'));", "1"},
		{"bytes to single", "x = typecast(uint8([0 0 128 63]), 'single'); printf('%g %s', x, class(x));", "1 single"},
		{"double to bytes", "printf('%d ', typecast(1, 'uint8'));", "0 0 0 0 0 0 240 63 "},
		{"little endian", "printf('%d ', typecast(uint16(258), 'uint8'));", "2 1 "},
		{"negative int", "printf('%d ', typecast(int8(-1), 'uint8'), typecast(uint8([255 255]), 'int16'));", "255 -1 "},
		{"int64 exact", "x = typecast(int64(9007199254740993), 'uint64'); printf('%d', x == uint64(9007199254740993));", "1"},
		{"round trip", "x = typecast(typecast(pi, 'uint8'), 'double'); printf('%d', x == pi);", "1"},
		{"row stays row", "printf('%d ', size(typecast(uint8([1 0 0 0]), 'uint16')));", "1 2 "},
		{"column stays column", "printf('%d ', size(typecast(uint8([1; 0; 0; 0]), 'uint16')));", "2 1 "},
		{"char", "disp(typecast(uint8([72 105]), 'char'));", "Hi\n"},
		csErrCase("bad length", "typecast(uint8([1 2 3]), 'uint16')", "typecast: incorrect number of input values to make output value"),
		csErrCase("bad class", "typecast(1, 'nope')", "typecast: cannot convert to nope class"),
	})
}

func TestCsWorkspace(t *testing.T) {
	csRunCases(t, []csCase{
		{"assignin base at top level", "assignin('base', 'zz', 5); printf('%d', zz);", "5"},
		{"evalin base at top level", "zz = 5; evalin('base', 'yy = zz + 1;'); printf('%d %d', yy, evalin('base', 'yy * 2'));", "6 12"},
		{"evalin catch string", "evalin('base', 'error(\"x\")', 'printf(\"caught\")');", "caught"},
		csErrCase("bad context", "assignin('nowhere', 'a', 1)", `assignin: CONTEXT must be "caller" or "base"`),
		csErrCase("bad name", "assignin('base', '1a', 1)", "assignin: invalid variable name in argument VARNAME"),
		{"from a function", "function g(), assignin('base', 'k', 1); end\ntry, g(); disp(k); catch err, disp(err.message); end",
			"1\n"},
	})
}
