package builtin_test

import "testing"

// The expectations in this file come from GNU Octave 11.3 output recorded
// in testdata/conformance/builtins2 (fix round 2).
func TestMathFix2(t *testing.T) {
	check(t, "bit functions", "a = bitand(int8(-1), int8(15)); b = bitor(int8(1), 300); c = bitand(1.5, 1); d = bitshift(int8(-8), -1); f = bitshift(1, 53); g = bitcmp(uint8(170)); h = bitget(5, 1:3); k = bitset(uint8(255), 1, 0); m = bitset(0, 3); msg = ''; try, bitor(uint16(1), uint8(2)); catch err, msg = err.message; end",
		"isa(a, 'int8') && a == 15", "b == 127", "c == 0", "d == -4", "f == 0", "g == 85", "islogical(h) && isequal(h, [true false true])",
		"k == 254", "m == 4", "isequal(msg, 'bitor: must have matching operand types')")
	check(t, "gcd lcm", "[g, c, d] = gcd(12, 18); r = lcm(-4, 6); msg = ''; try, gcd('a', 2); catch err, msg = err.message; end",
		"g == 6 && c == -1 && d == 1", "r == -12", "isequal(msg, 'gcd: invalid class combination for gcd: char and double')")
	check(t, "any ignores NaN", "a = any(NaN); b = all([1 NaN]); c = any({1});", "!a", "b", "isequal(size(c), [0 0])")
	check(t, "diff order overflow", "a = diff([1 4 9 16], 4); b = diff([1 2 4; 8 16 32], 2); c = size(diff(zeros(0, 3)));",
		"isequal(a, [3 5 7])", "isequal(b, [1; 8])", "isequal(c, [0 1])")
	check(t, "idivide fix quirk", "a = idivide(int32(-7), int32(0)); b = idivide(int8(-128), int8(-1)); c = idivide(int32(7), 2.5); d = idivide(intmax('int64'), int64(3)); f = mod(intmax('int64'), 10);",
		"a == -2147483647", "b == 127", "c == 2", "d - int64(3074457345618258432) == 170", "f == 7")
	check(t, "max min", "a = max(-5, 3i); b = min([1+1i 1-1i]); c = max([1 2; 3 4], [], 'all'); d = max([1 9; 3 4], [], [1 2]); f = max(int8(1), int16(2)); g = mod(5, Inf); h = gamma(-Inf);",
		"a == -5", "isequal(b, 1-1i)", "c == 4", "d == 9", "f == 2", "isnan(g)", "h == Inf")
	check(t, "stats", "a = median(int8([1 2 4 9])); b = var([1 2 3 4], [0.1 0.2 0.3 0.4]); c = var(zeros(0, 3)); m1 = ''; try, var(int8([1 2])); catch err, m1 = err.message; end; m2 = ''; try, mode('hello'); catch err, m2 = err.message; end",
		"isa(a, 'int8') && a == 3", "abs(b - 1) < 1e-15", "isscalar(c) && isnan(c)",
		"isequal(m1, 'var: X must be a floating point numeric vector or matrix')", "isequal(m2, 'mode: X must be a numeric array')")
	check(t, "mapper text rule", "a = abs('a'); b = real('a'); m = ''; try, conj('a'); catch err, m = err.message; end; n = ''; try, round({1}); catch err, n = err.message; end",
		"a == 97", "b == 97", "isequal(m, 'conj: argument must be numeric')", "isequal(n, 'round: not defined for cell')")
	check(t, "atan2 hypot", "a = hypot(3, 4, 12); b = hypot(3 + 4i, 0); c = hypot(int8(3), int8(4)); m = ''; try, atan2(1i, 1); catch err, m = err.message; end",
		"a == 13", "b == 5", "isa(c, 'double') && c == 5", "isequal(m, 'atan2: not defined for complex numbers')")
	check(t, "cast", "a = cast(5, 'like', int8(1)); m = ''; try, cast(5, 'cell'); catch err, m = err.message; end",
		"isa(a, 'int8') && a == 5", "isequal(m, \"cast: type conversion to 'cell' is not supported\")")
	check(t, "nnz family", "a = nonzeros([1 0; 0 2]); b = nzmax([1 0 2]); c = size(nonzeros([]));", "isequal(a, [1; 2])", "b == 3", "isequal(c, [0 1])")
}

func TestArrFix2(t *testing.T) {
	check(t, "special matrices", "a = hankel([1 2 3]); b = hankel([1 2 3], [3 4 5]); c = invhilb(2); d = hadamard(4); r = rosser(); w = wilkinson(3); g = gallery('minij', 3); m = magic(int8(3));",
		"isequal(a, [1 2 3; 2 3 0; 3 0 0])", "isequal(b, [1 2 3; 2 3 4; 3 4 5])", "isequal(c, [4 -6; -6 12])",
		"isequal(d, [1 1 1 1; 1 -1 1 -1; 1 1 -1 -1; 1 -1 -1 1])", "isequal(r(1, 1:3), [611 196 -192]) && issymmetric(r)",
		"isequal(w, [1 1 0; 1 0 1; 0 1 1])", "isequal(g, [1 1 1; 1 2 2; 1 2 3])", "isa(m, 'int8') && isequal(m, int8(magic(3)))")
	check(t, "shiftdim", "A = reshape(1:6, 1, 2, 3); [n, ns] = shiftdim(A); s = size(shiftdim(A, 1)); p = size(shiftdim([1 2 3], -1));",
		"isequal(n, [1 3 5; 2 4 6]) && ns == 1", "isequal(s, [2 3])", "isequal(p, [1 1 3])")
	check(t, "linspace symmetric", "a = linspace(0, 0.3, 4) == [0 0.1 0.2 0.3]; b = linspace(1, Inf, 3); c = size(linspace(0, 1, 0));",
		"isequal(a, [true false true true])", "b(1) == 1 && isnan(b(2)) && b(3) == Inf", "isequal(c, [1 0])")
	check(t, "sets", "[tf, loc] = ismember([1 5 2 2], [2 1 2]); a = union([], [1 2]); b = size(union([], [])); c = size(unique(zeros(1, 0))); d = lookup({'a', 'c', 'e'}, {'a', 'b', 'f'});",
		"isequal(loc, [2 0 3 3])", "isequal(a, [1; 2])", "isequal(b, [0 1])", "isequal(c, [0 1])", "isequal(d, [1 1 3])")
	check(t, "interp1 NA and discontinuity", "a = interp1([1 2 3], [10 20 40], 4); b = interp1([1 1 2], [1 2 3], 1.5); c = interp1([1 2 3], [10 20 40], 2.5, 'LINEAR');",
		"isna(a)", "b == 2.5", "c == 30")
	check(t, "generic containers", "a = nchoosek('abc', 2); b = diag({1, 2}); [P, Q] = meshgrid({1}, 2); c = accumarray([1; 2; 1], [10; 20; 30]); m = ''; try, accumarray([1 2 1], [10 20 30]); catch err, m = err.message; end",
		"isequal(a, ['ab'; 'ac'; 'bc'])", "iscell(b) && isequal(size(b), [2 2]) && isempty(b{2, 1})", "iscell(P) && Q == 2", "isequal(c, [40; 20])",
		"isequal(m, 'accumarray: dimension mismatch')")
}

func TestLaFix2(t *testing.T) {
	check(t, "poly helpers", "s = polyout([1 -2 3], 'z'); a = polyreduce([0 0 1 2]); b = polyaffine([1 2], [1 2]); c = conv2([1 2; 3 4], [1 1]); r = size(roots(5)); m = ''; try, conv([], [1 2]); catch err, m = err.message; end",
		"isequal(s, '1*z^2 - 2*z^1 + 3')", "isequal(a, [1 2])", "isequal(b, [0.5 1.5])", "isequal(c, [1 3 2; 3 7 4])", "isequal(r, [0 1])",
		"isequal(m, 'conv: both arguments A and B must be vectors')")
	check(t, "trace det inv norm", "a = trace(ones(2, 3)); b = det(int8([1 2; 3 4])); c = inv(0); d = norm([1 2; 3 4], 3); f = kron(int8([1 2]), int8([1 2]));",
		"a == 2", "b == -2", "c == Inf", "abs(d - 5.7331) < 1e-4", "isa(f, 'double') && isequal(f, [1 2 2 4])")
}
