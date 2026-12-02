package builtin_test

import "testing"

func TestMathSumProd(t *testing.T) {
	check(t, "sum", "A = [1 2; 3 4]; a = sum([1 2 3]); b = sum(A); c = sum(A, 2); d = sum(A, 3); f = sum(sum(A)); g = sum(5); h = sum([1+2i, 3]);",
		"a == 6", "isequal(b, [4 6])", "isequal(c, [3; 7])", "isequal(d, A)", "f == 10", "g == 5", "isequal(h, 4 + 2i)")
	check(t, "sum empty", "a = sum([]); b = sum(zeros(3, 0)); c = sum(zeros(0, 3)); d = sum([], 2); f = sum([], 1); g = prod([]); h = sum(zeros(1, 0)); k = prod(zeros(0, 3));",
		"isequal(a, 0)", "isequal(size(b), [1 0])", "isequal(c, [0 0 0])", "isequal(size(d), [0 1])", "isequal(size(f), [1 0])",
		"isequal(g, 1)", "isequal(h, 0)", "isequal(k, [1 1 1])")
	check(t, "sum classes", "a = sum(int8([100 100])); b = sum(int8([100 100 -100])); c = sum([true true true]); d = sum('ab'); f = sum(single([1 2])); g = sum(int8([100 100]), 'double'); h = sum([true true], 'native'); k = sum(uint8([200 100]), 'native'); m = sum(int32([1 2 3]));",
		"isa(a, 'double') && a == 200", "b == 100", "isa(c, 'double') && c == 3", "d == 195 && isa(d, 'double')", "isa(f, 'single') && f == 3",
		"isa(g, 'double') && g == 200", "islogical(h) && h", "isa(k, 'uint8') && k == 255", "isa(m, 'double') && m == 6")
	check(t, "prod", "a = prod([1 2 3 4]); b = prod([1 2; 3 4]); c = prod([1 2; 3 4], 2); d = prod(int8([10 20])); f = prod([2i 2i]);",
		"a == 24", "isequal(b, [3 8])", "isequal(c, [2; 12])", "isa(d, 'double') && d == 200", "f == -4")
	check(t, "cumulative", "a = cumsum([1 2 3]); b = cumsum([1 2; 3 4]); c = cumsum([1 2; 3 4], 2); d = cumprod([1 2 3 4]); f = cumsum([]); g = cumsum(int8([100 100 -100])); h = cumsum([true true]); k = cumprod([1 2; 3 4]); m = cumsum(zeros(0, 3));",
		"isequal(a, [1 3 6])", "isequal(b, [1 2; 4 6])", "isequal(c, [1 3; 3 7])", "isequal(d, [1 2 6 24])", "isequal(size(f), [0 0])",
		"isa(g, 'int8') && isequal(g, int8([100 127 27]))", "isa(h, 'double') && isequal(h, [1 2])", "isequal(k, [1 2; 3 8])", "isequal(size(m), [0 3])")
	check(t, "sumsq nnz", "a = sumsq([1 2 3]); b = sumsq([1 2; 3 4]); c = sumsq(3 + 4i); d = nnz([1 0 2 0]); f = nnz([]); g = meansq([1 2 3]);",
		"a == 14", "isequal(b, [10 20])", "c == 25", "d == 2", "f == 0", "abs(g - 14/3) < 1e-15")
	check(t, "errors", "m1 = ''; try, sum(1, 0); catch err, m1 = err.message; end; m2 = ''; try, sum({1}); catch err, m2 = err.message; end; m3 = ''; try, sum(); catch err, m3 = err.message; end",
		"isequal(m1, 'sum: invalid dimension DIM = 0')", "isequal(m2, \"sum: wrong type argument 'cell'\")", "strncmp(m3, 'Invalid call to sum', 19)")
}

func TestMathAnyAll(t *testing.T) {
	check(t, "any all", "A = [1 0; 1 1]; a = any([0 0 1]); b = all([1 1 0]); c = any(A); d = all(A); f = all(A, 2); g = any([]); h = all([]); k = any(zeros(0, 3)); m = all(zeros(0, 3)); n = any(NaN); p = all(zeros(1, 0)); q = any(A(:)); r = all('abc'); s = any(0i);",
		"a && islogical(a)", "!b", "isequal(c, [true true])", "isequal(d, [true false])", "isequal(f, [false; true])",
		"isequal(g, false)", "isequal(h, true)", "isequal(k, [false false false])", "isequal(m, [true true true])", "!n", "isequal(p, true)", "q", "r", "!s")
}

func TestMathMaxMin(t *testing.T) {
	check(t, "one arg", "A = [1 5 3; 4 2 6]; a = max([3 9 2]); b = min([3 9 2]); [m, i] = max([3 9 2]); [n, j] = min([3 9 2]); c = max(A); d = max(A, [], 2); [f, k] = min(A, [], 2); g = max(A, [], 1); h = max(5);",
		"a == 9", "b == 2", "m == 9 && i == 2", "n == 2 && j == 3", "isequal(c, [4 5 6])", "isequal(d, [5; 6])",
		"isequal(f, [1; 2]) && isequal(k, [1; 2])", "isequal(g, [4 5 6])", "h == 5")
	check(t, "nan", "a = max([1 NaN 3]); b = min([NaN 2 NaN]); c = max([NaN NaN]); [m, i] = max([NaN 4 2]); d = max(NaN, 1); f = min([1 NaN], [NaN NaN]); [g, k] = max([NaN NaN]);",
		"a == 3", "b == 2", "isnan(c)", "m == 4 && i == 2", "d == 1", "f(1) == 1 && isnan(f(2))", "isnan(g) && k == 1")
	check(t, "empty", "a = max([]); b = min(zeros(1, 0)); c = max(zeros(3, 0)); [m, i] = max([]); d = max(zeros(0, 3));",
		"isequal(size(a), [0 0])", "isempty(b)", "isequal(size(c), [1 0])", "isempty(m) && isempty(i)", "isequal(size(d), [0 3])")
	check(t, "two args", "a = max(3, 5); b = max([1 5 3], 2); c = min([1 5 3], [4 2 6]); d = max([1; 2], [0 3]); f = max(int8(5), 3); g = min(2.5, int8(7)); msg = ''; try, max([1 2], [1 2 3]); catch err, msg = err.message; end",
		"a == 5", "isequal(b, [2 5 3])", "isequal(c, [1 2 3])", "isequal(d, [1 3; 2 3])", "isa(f, 'int8') && f == 5", "isa(g, 'int8') && g == 3",
		"isequal(msg, 'max: nonconformant arguments (op1 is 1x2, op2 is 1x3)')")
	check(t, "classes", "a = max(int8([3 9 2])); b = max([true false]); c = max('ab'); d = max(single([1 2])); f = max([1+i, 3, -4i]); [g, k] = max([3 9 9]); h = max(uint8([200 250]));",
		"isa(a, 'int8') && a == 9", "islogical(b) && b == 1", "c == 98 && isa(c, 'double')", "isa(d, 'single') && d == 2", "isequal(f, -4i)",
		"g == 9 && k == 2", "isa(h, 'uint8') && h == 250")
	check(t, "cummax cummin range", "a = cummax([1 3 2 5 4]); b = cummin([5 3 4 1 2]); [w, iw] = cummax([1 3 2 5 4]); c = cummax([1 2; 3 1]); d = cummax([1 2; 3 1], 2); f = range([1 5 3]); g = range([1 2; 5 9]); h = cummin([NaN 2 NaN 1]);",
		"isequal(a, [1 3 3 5 5])", "isequal(b, [5 3 3 1 1])", "isequal(w, [1 3 3 5 5]) && isequal(iw, [1 2 2 4 4])", "isequal(c, [1 2; 3 2])",
		"isequal(d, [1 2; 3 3])", "f == 4", "isequal(g, [4 7])", "isnan(h(1)) && isequal(h(2:4), [2 2 1])")
}

func TestMathStats(t *testing.T) {
	check(t, "mean", "A = [1 2; 3 4]; a = mean([1 2 3 4]); b = mean(A); c = mean(A, 2); d = mean([]); f = mean(zeros(0, 3)); g = mean(int8([100 100])); h = mean([1 2 4], 'omitnan'); k = mean([1 NaN 4], 'omitnan'); m = mean(single([1 2])); n = mean([true false]); p = mean([1+i, 3+3i]); q = mean(A, 'all'); r = mean(5);",
		"a == 2.5", "isequal(b, [2 3])", "isequal(c, [1.5; 3.5])", "isnan(d) && isscalar(d)", "isequal(size(f), [1 3]) && all(isnan(f))",
		"isa(g, 'double') && g == 100", "abs(h - 7/3) < 1e-15", "k == 2.5", "isa(m, 'single') && m == 1.5", "n == 0.5", "isequal(p, 2 + 2i)", "q == 2.5", "r == 5")
	check(t, "median", "a = median([3 1 2]); b = median([4 1 3 2]); c = median([1 2; 3 4; 5 9]); d = median([1 NaN 3]); f = median([]); g = median([1 2; 3 4], 2); h = median(7); k = median(int8([1 2 3 4]));",
		"a == 2", "b == 2.5", "isequal(c, [3 4])", "isnan(d)", "isnan(f)", "isequal(g, [1.5; 3.5])", "h == 7", "k == 2.5 || k == 3")
	check(t, "mode", "a = mode([1 2 2 3 3]); [m, f, c] = mode([1 2 2 3 3]); b = mode([1 2; 1 3; 4 3]); d = mode([5 5 1 1 1]); g = mode([]); [m2, f2] = mode([7 8 9]);",
		"a == 2", "m == 2 && f == 2", "iscell(c) && isequal(c{1}, [2; 3])", "isequal(b, [1 3])", "d == 1", "isnan(g)", "m2 == 7 && f2 == 1")
	check(t, "var std", "x = [2 4 4 4 5 5 7 9]; a = var(x); b = var(x, 1); c = std(x, 1); d = std(x); f = var(5); g = std(5); h = var([1 2; 3 6]); k = var([1 2; 3 6], 0, 2); m = std([1 2; 3 6], 1, 2); n = var([]); p = std(single([1 2 3])); q = var([1 3], []);",
		"abs(a - 32/7) < 1e-14", "b == 4", "c == 2", "abs(d - sqrt(32/7)) < 1e-14", "f == 0", "g == 0", "isequal(h, [2 8])", "isequal(k, [0.5; 4.5])",
		"isequal(m, [0.5; 1.5])", "isnan(n)", "isa(p, 'single') && p == 1", "q == 2")
	check(t, "center", "a = center([1 2 3]); b = center([1 2; 3 6]); c = center([1 2; 3 6], 2);",
		"isequal(a, [-1 0 1])", "isequal(b, [-1 -2; 1 2])", "isequal(c, [-0.5 0.5; -1.5 1.5])")
	// UNVERIFIED: cov(x, y) follows Octave >= 8 (2x2 matrix of the two
	// variables x(:) and y(:)); older versions returned a scalar.
	check(t, "cov corr", "x = [1 2 3 4]; y = [2 4 6 9]; a = cov(x); b = cov(x, y); c = corr(x', y'); d = corrcoef(x, y); f = cov([1 2; 3 4; 5 7]); g = corr([1 2 3]', [3 2 1]'); h = corrcoef([1 2; 2 4; 3 7]); k = cov(x, 1); m = corr(x, y);",
		"abs(a - 5/3) < 1e-14", "isequal(size(b), [2 2]) && abs(b(1, 2) - 23/6) < 1e-14 && abs(b(2, 2) - 8.916666666666666) < 1e-13",
		"abs(c - 11.5/sqrt(5*26.75)) < 1e-14", "isequal(size(d), [2 2]) && d(1, 1) == 1 && abs(d(1, 2) - c) < 1e-14",
		"isequal(f, [4 5; 5 6.333333333333333]) || max(max(abs(f - [4 5; 5 19/3]))) < 1e-14", "abs(g + 1) < 1e-15", "h(2, 2) == 1 && abs(h(1, 2) - 5/sqrt(2*114/9)) < 1e-14",
		"k == 1.25", "abs(m - c) < 1e-14")
}

func TestMathVectorOps(t *testing.T) {
	check(t, "dot", "a = dot([1 2 3], [4 5 6]); b = dot([1 2 3], [4; 5; 6]); c = dot([1 2; 3 4], [5 6; 7 8]); d = dot([1 2; 3 4], [5 6; 7 8], 2); f = dot([1i 2], [1i 2]); msg = ''; try, dot([1 2], [1 2 3]); catch err, msg = err.message; end",
		"a == 32", "b == 32", "isequal(c, [26 44])", "isequal(d, [17; 53])", "f == 5", "isequal(msg, 'dot: sizes of X and Y must match')")
	check(t, "cross", "a = cross([1 0 0], [0 1 0]); b = cross([1 2 3], [4 5 6]); c = cross([1; 0; 0], [0; 1; 0]); d = cross([1 0 0; 0 1 0], [0 1 0; 0 0 1], 2); msg = ''; try, cross([1 2], [3 4]); catch err, msg = err.message; end",
		"isequal(a, [0 0 1])", "isequal(b, [-3 6 -3])", "isequal(c, [0; 0; 1])", "isequal(d, [0 0 1; 1 0 0])",
		"isequal(msg, 'cross: must have at least one dimension with 3 elements')")
	check(t, "diff", "a = diff([1 4 9 16]); b = diff([1 4 9 16], 2); c = diff([1 2; 4 8]); d = diff([1 2; 4 8], 1, 2); f = diff(5); g = diff([]); h = diff(uint8([5 3 9])); k = diff([1 2 3]'); m = diff([true false true]); n = diff([1 3], 5);",
		"isequal(a, [3 5 7])", "isequal(b, [2 2])", "isequal(c, [3 6])", "isequal(d, [1; 4])", "isempty(f)", "isempty(g)",
		"isa(h, 'uint8') && isequal(h, uint8([0 6]))", "isequal(k, [1; 1])", "isequal(m, [-1 1])", "isempty(n)")
	check(t, "trapz", "a = trapz([1 2 3]); b = trapz([0 1 2], [0 1 4]); c = trapz([1 2; 3 4]); d = trapz([1 2; 3 4], 2); f = cumtrapz([1 2 3]); g = cumtrapz([0 2 4], [1 2 3]); h = trapz([0 0.5 1], [1 2; 3 4; 5 6]); k = trapz([]); m = trapz([], [1 2; 3 4], 2);",
		"a == 4", "b == 3", "isequal(c, [2 3])", "isequal(d, [1.5; 3.5])", "isequal(f, [0 1.5 4])", "isequal(g, [0 3 8])", "isequal(h, [3 4])", "isequal(size(k), [1 0])",
		"isequal(m, [1.5; 3.5])")
}
