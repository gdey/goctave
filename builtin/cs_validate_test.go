package builtin_test

import "testing"

func TestCsAssert(t *testing.T) {
	// The calls go through feval, which gives assert no source text to
	// quote: the message then names the parameters of assert.m. (A direct
	// call quotes the argument text, e.g. "assert (false) failed"; that is
	// covered by the conformance corpus.) The table layout is the one of
	// Octave 11; UNVERIFIED for the rows whose reason is not in the goldens
	// (NaN / Inf mismatch, Rel err, struct).
	const head = "ASSERT errors for:  assert (cond,expected,tol)\n\n  Location  |  Observed  |  Expected  |  Reason\n"
	const inner = "ASSERT errors for:  assert (cond {i},expected {i},tol)\n\n  Location  |  Observed  |  Expected  |  Reason\n"
	csRunCases(t, []csCase{
		{"passing forms", "assert(true); assert([1 1 1]); assert(3, 3); assert('abc', 'abc'); assert({1, 'a'}, {1, 'a'});" +
			"assert(pi, 3.14159, 1e-5); assert(100, 101, -0.02); assert(NaN, NaN); assert([1 Inf -Inf], [1 Inf -Inf]);" +
			"assert(struct('a', {1, 2}), struct('a', {1, 2})); assert(single(1), 1, eps); assert([], []); assert(true, 'not shown'); disp('ok');", "ok\n"},
		csErrCase("false", "feval('assert', false)", "assert (cond) failed"),
		csErrCase("empty", "feval('assert', [])", "assert (cond) failed"),
		csErrCase("some zero", "feval('assert', [1 0 1])", "assert (cond) failed"),
		csErrCase("errmsg", "assert(false, 'value %d is bad', 7)", "value 7 is bad"),
		{"errmsg id", "try, assert(false, 'my:id', 'value %d is bad', 7); catch err, printf('%s|%s', err.message, err.identifier); end", "value 7 is bad|my:id"},
		csErrCase("scalar mismatch", "feval('assert', 3, 4)", head+
			"     ()           3            4         Abs err 1 exceeds tol 0 by 1"),
		csErrCase("vector mismatch", "feval('assert', [1 2 3], [1 5 3])", head+
			"    (2)           2            5         Abs err 3 exceeds tol 0 by 3"),
		csErrCase("two mismatches", "feval('assert', [1 2 3], [0 2 5])", head+
			"    (1)           1            0         Abs err 1 exceeds tol 0 by 1\n"+
			"    (3)           3            5         Abs err 2 exceeds tol 0 by 2"),
		csErrCase("matrix mismatch", "feval('assert', [1 2; 3 4], [1 5; 3 4])", head+
			"   (1,2)          2            5         Abs err 3 exceeds tol 0 by 3"),
		csErrCase("dimension mismatch", "feval('assert', [1 2 3], [1 2])", head+
			"     .          O(1x3)       E(1x2)      Dimensions don't match"),
		csErrCase("string mismatch", "feval('assert', 'abc', 'abd')", head+
			"     []         'abc'        'abd'       Strings don't match"),
		csErrCase("string vs number", "feval('assert', 1, 'a')", head+
			"     []           O            E         Expected string, but observed number"),
		csErrCase("abs tol", "feval('assert', pi, 3, 0.1)", head+
			"     ()         3.1416         3         Abs err 0.14159 exceeds tol 0.1 by 0.04"),
		csErrCase("rel tol", "feval('assert', 100, 110, -0.05)", head+
			"     ()          100          110        Rel err 0.090909 exceeds tol 0.05 by 0.04"),
		csErrCase("class mismatch", "feval('assert', single(1), 1)", head+
			"     ()           O            E         Class single != double"),
		csErrCase("nan mismatch", "feval('assert', 1, NaN)", head+
			"     ()           1           NaN        'NaN' mismatch"),
		csErrCase("inf mismatch", "feval('assert', Inf, -Inf)", head+
			"     ()          Inf          -Inf       'Inf' mismatch"),
		csErrCase("struct mismatch", "feval('assert', struct('a', 1), struct('a', 2))", head+
			"     ()           O            E         Structure configuration error"),
		csErrCase("cell mismatch", "feval('assert', {1}, {2})", inner+
			"     ()           1            2         Abs err 1 exceeds tol 0 by 1"),
	})
}

func TestCsValidateattributes(t *testing.T) {
	// UNVERIFIED: exact wording of the validateattributes messages.
	csRunCases(t, []csCase{
		{"passing", "validateattributes(5, {'numeric'}, {'scalar', 'positive', 'integer'});" +
			"validateattributes([1 2 3], {'numeric'}, {'vector', 'row', 'numel', 3, 'size', [1 3], '>=', 1, '<', 4, '>', 0, '<=', 3, 'increasing', 'finite', 'real', 'nonnegative', '2d', 'nonempty'});" +
			"validateattributes([1; 2], {'double', 'single'}, {'column', 'size', [2 NaN]});" +
			"validateattributes('abc', {'char'}, {'nonempty'}); validateattributes(int8(4), {'integer'}, {'even'});" +
			"validateattributes(true, {'logical', 'numeric'}, {'binary'}); validateattributes(1.5, {'float'}, {}); validateattributes({}, {}, {}); disp('ok');", "ok\n"},
		csErrCase("class", "validateattributes('a', {'numeric'}, {})", "input must be of class:\n\n  double int16 int32 int64 int8 single uint16 uint32 uint64 uint8\n\nbut was of class char"),
		csErrCase("classes", "validateattributes('a', {'numeric', 'logical'}, {})", "input must be of class:\n\n  double int16 int32 int64 int8 logical single uint16 uint32 uint64 uint8\n\nbut was of class char"),
		csErrCase("positive", "validateattributes(-1, {'numeric'}, {'positive'})", "input must be positive"),
		csErrCase("positive zero", "validateattributes(0, {'numeric'}, {'positive'})", "input must be positive"),
		csErrCase("nonnegative", "validateattributes([1 -1], {'numeric'}, {'nonnegative'})", "input must be nonnegative"),
		csErrCase("integer with names", "validateattributes(1.5, {'numeric'}, {'integer'}, 'myfn', 'X')", "myfn: X must be integer"),
		csErrCase("argument index", "validateattributes(1.5, {'numeric'}, {'integer'}, 'myfn', 'X', 2)", "myfn: X (argument #2) must be integer"),
		csErrCase("scalar", "validateattributes([1 2], {'numeric'}, {'scalar'})", "input must be scalar"),
		csErrCase("vector", "validateattributes(ones(2), {'numeric'}, {'vector'})", "input must be vector"),
		csErrCase("row", "validateattributes([1; 2], {'numeric'}, {'row'})", "input must be row"),
		csErrCase("column", "validateattributes([1 2], {'numeric'}, {'column'})", "input must be column"),
		csErrCase("2d", "validateattributes(ones(2, 2, 2), {'numeric'}, {'2d'})", "input must be 2d"),
		csErrCase("nonempty", "validateattributes([], {'numeric'}, {'nonempty'})", "input must be nonempty"),
		csErrCase("finite", "validateattributes([1 Inf], {'numeric'}, {'finite'})", "input must be finite"),
		csErrCase("real", "validateattributes(1i, {'numeric'}, {'real'})", "input must be real"),
		csErrCase("size", "validateattributes([1 2], {'numeric'}, {'size', [2 2]})", "input must be of size 2x2 but was 1x2"),
		csErrCase("numel", "validateattributes([1 2], {'numeric'}, {'numel', 3})", "input must have 3 elements"),
		csErrCase("greater", "validateattributes([1 2], {'numeric'}, {'>', 1})", "input must be greater than 1.000000"),
		csErrCase("greater equal", "validateattributes([1 2], {'numeric'}, {'>=', 2})", "input must be greater than or equal to 2.000000"),
		csErrCase("less", "validateattributes([1 2], {'numeric'}, {'<', 2})", "input must be less than 2.000000"),
		csErrCase("less equal", "validateattributes([1 2], {'numeric'}, {'<=', 1.5})", "input must be less than or equal to 1.500000"),
		csErrCase("unknown attribute", "validateattributes(1, {'numeric'}, {'bogus'})", "validateattributes: unknown ATTRIBUTE bogus"),
		csErrCase("too few args", "validateattributes(1, {'numeric'})", "Invalid call to validateattributes"),
	})
}
