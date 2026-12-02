package builtin_test

import "testing"

func TestArrSort(t *testing.T) {
	arrRun(t, []arrCase{
		{"sort basic", "a = sort([3 1 2]); b = sort([3 1 2], 'descend'); [s, i] = sort([30 10 20]); c = sort([3 1; 2 4]); d = sort([3 1; 2 4], 2); e = sort('hello'); f = sort([3; 1; 2]); g = sort([5 2 9], 'ascend'); h = sort([]); k = sort([3 1; 2 4], 1, 'descend'); m = sort([3 1; 2 4], 2, 'descend'); mm = ''; try, sort([3 1; 2 4], 'descend', 2); catch err, mm = err.message; end",
			[]string{"isequal(a, [1 2 3])", "isequal(b, [3 2 1])", "isequal(s, [10 20 30]) && isequal(i, [2 3 1])", "isequal(c, [2 1; 3 4])", "isequal(d, [1 3; 2 4])",
				"ischar(e) && isequal(e, 'ehllo')", "isequal(f, [1; 2; 3])", "isequal(g, [2 5 9])", "isequal(size(h), [0 0])", "isequal(k, [3 4; 2 1])",
				"isequal(m, [3 1; 4 2])", "isequal(mm, 'sort: DIM argument must precede MODE argument')"}},
		{"sort stable", "[s, i] = sort([2 1 2 1]); [t, j] = sort([2 1 2 1], 'descend'); [u, k] = sort([1 1 1]);",
			[]string{"isequal(i, [2 4 1 3])", "isequal(j, [1 3 2 4])", "isequal(k, [1 2 3])"}},
		{"sort nan", "a = sort([3 NaN 1]); b = sort([3 NaN 1], 'descend'); [s, i] = sort([NaN 2 NaN 1]);",
			[]string{"a(1) == 1 && a(2) == 3 && isnan(a(3))", "isnan(b(1)) && b(2) == 3 && b(3) == 1", "isequal(i, [4 2 1 3])"}},
		{"sort classes", "a = sort(int8([3 -1 2])); b = sort([true false true]); c = sort(single([2 1])); d = sort([1+2i, 0.5, -3]); e = sort([1i, -1, 1]); f = sort(uint64([18446744073709551615 18446744073709551614]));",
			[]string{"isa(a, 'int8') && isequal(a, int8([-1 2 3]))", "islogical(b) && isequal(b, [false true true])", "isa(c, 'single')",
				"isequal(d, [0.5, 1+2i, -3])", "isequal(e, [1, 1i, -1])", "f(1) == uint64(18446744073709551614)"}},
		{"sort cellstr", "[s, i] = sort({'b', 'c', 'a'}); t = sort({'pear'; 'apple'; 'fig'}); u = sort({'b', 'a'}, 'descend');",
			[]string{"isequal(s, {'a', 'b', 'c'})", "isequal(i, [3 1 2])", "isequal(t, {'apple'; 'fig'; 'pear'})", "isequal(u, {'b', 'a'})"}},
		{"sort nd", "x = reshape([4 3 2 1 8 7 6 5], 2, 2, 2); a = sort(x, 3); [b, i] = sort(x, 2);",
			[]string{"isequal(a, x)", "b(1, 1, 1) == 2 && b(1, 2, 1) == 4", "i(1, 1, 2) == 2"}},
		{"sortrows", "A = [3 1; 1 2; 2 0]; a = sortrows(A); b = sortrows(A, 2); c = sortrows(A, -1); [s, i] = sortrows([1 2; 1 1; 0 5], [1 -2]); d = sortrows({'pear'; 'apple'; 'fig'}); e = sortrows(['cb'; 'ab'; 'ca']); [f, j] = sortrows([2; 1; 2]);",
			[]string{"isequal(a, [1 2; 2 0; 3 1])", "isequal(b, [2 0; 3 1; 1 2])", "isequal(c, [3 1; 2 0; 1 2])", "isequal(s, [0 5; 1 2; 1 1])", "isequal(i, [3; 1; 2])",
				"isequal(d, {'apple'; 'fig'; 'pear'})", "isequal(e, ['ab'; 'ca'; 'cb'])", "isequal(j, [2; 1; 3])"}},
		{"issorted", "a = issorted([1 2 2 3]); b = issorted([3 2 1]); c = issorted([3 2 1], 'descend'); d = issorted([]); e = issorted([3 2 1], 'either'); f = issorted({'a', 'b'}); g = issorted([1 2; 1 1], 'rows');",
			[]string{"a", "!b", "c", "d", "e", "f", "!g"}},
	})
	arrRunErrors(t, []arrErrCase{
		{"sort mode", "x = sort([1 2], 'up');", `sort: MODE must be either "ascend" or "descend"`},
		{"sort cell", "x = sort({1, 2});", "sort: only cell arrays of character strings may be sorted"},
	})
}

func TestArrSets(t *testing.T) {
	arrRun(t, []arrCase{
		// Octave >= 7: index outputs are column vectors and report the
		// first occurrence unless "last" (or "legacy") is given.
		{"unique", "a = unique([3 1 2 3 1]); [u, i, j] = unique([10 20 10 30]); b = unique([3; 1; 3]); c = unique([1 2; 2 3]); d = unique('mississippi'); e = unique([]); f = unique(zeros(1, 0)); g = unique([1 1 1 1]); h = unique(int8([2 1 2]));",
			[]string{"isequal(a, [1 2 3])", "isequal(u, [10 20 30])", "isequal(i, [1; 2; 4])", "isequal(j, [1; 2; 1; 3])", "isequal(b, [1; 3])", "isequal(c, [1; 2; 3])",
				"ischar(d) && isequal(d, 'imps')", "isequal(size(e), [0 0])", "isequal(size(f), [0 1])", "g == 1", "isa(h, 'int8') && isequal(h, int8([1 2]))"}},
		{"unique options", "[u, i] = unique([5 5 7], 'first'); [v, k] = unique([5 5 7], 'last'); a = unique([3 1 3 2], 'stable'); b = unique([1 2; 1 2; 0 1], 'rows'); [c, ci, cj] = unique([1 2; 1 2; 0 1], 'rows'); [w, wi, wj] = unique([10 20 10], 'legacy'); n = unique([NaN 1 NaN]);",
			[]string{"isequal(i, [1; 3])", "isequal(k, [2; 3])", "isequal(a, [3 1 2])", "isequal(b, [0 1; 1 2])", "isequal(ci, [3; 1]) && isequal(cj, [2; 2; 1])",
				"isequal(wi, [3 2]) && isequal(wj, [1 2 1])", "numel(n) == 3 && n(1) == 1"}},
		{"unique cellstr", "u = unique({'b', 'a', 'b'}); [v, i, j] = unique({'pear', 'apple', 'fig', 'apple'}); w = unique({'b'; 'a'; 'b'});",
			[]string{"isequal(u, {'a', 'b'})", "isequal(v, {'apple', 'fig', 'pear'})", "isequal(i, [2; 3; 1])", "isequal(j, [3; 1; 2; 1])", "isequal(w, {'a'; 'b'})"}},
		{"union", "a = union([1 3 5], [3 4]); [c, ia, ib] = union([5 1 3], [3 5 7]); b = union([1; 2], [2 3]); d = union({'b', 'a'}, {'c', 'a'}); e = union([1 2; 3 4], [3 4; 5 6], 'rows'); f = union([], [2 1]); g = union([3 1], [2 1], 'stable');",
			[]string{"isequal(a, [1 3 4 5])", "isequal(c, [1 3 5 7])", "isequal(ia, [2; 3; 1]) && isequal(ib, 3)", "isequal(b, [1; 2; 3])", "isequal(d, {'a', 'b', 'c'})",
				"isequal(e, [1 2; 3 4; 5 6])", "isequal(f, [1; 2])", "isequal(g, [3 1 2])"}},
		{"intersect", "a = intersect([1 2 3 4], [3 4 5]); [c, ia, ib] = intersect([5 1 3], [3 5 7]); b = size(intersect([1 2], [3 4])); d = intersect({'a', 'b', 'c'}, {'b', 'c', 'd'}); e = intersect([1 2; 3 4], [3 4; 5 6], 'rows'); f = intersect([1; 2; 3], [2 3]);",
			[]string{"isequal(a, [3 4])", "isequal(c, [3 5])", "isequal(ia, [3; 1]) && isequal(ib, [1; 2])", "isequal(b, [1 0])", "isequal(d, {'b', 'c'})", "isequal(e, [3 4])",
				"isequal(f, [2; 3])"}},
		{"setdiff setxor", "a = setdiff([1 2 3 4 5], [2 4]); b = size(setdiff([1 2], [1 2])); [c, ia] = setdiff([5 1 3 1], [3]); d = setdiff({'pear', 'apple', 'fig', 'apple'}, {'apple'}); e = setdiff([1 2; 3 4], [3 4], 'rows'); f = setxor([1 2 3], [2 3 4]); [g, ga, gb] = setxor([5 1], [1 7]); h = setdiff([3; 1; 2], 2); k = setdiff({'a', 'b'}, 'a');",
			[]string{"isequal(a, [1 3 5])", "isequal(b, [1 0])", "isequal(c, [1 5]) && isequal(ia, [2; 1])", "isequal(d, {'fig', 'pear'})", "isequal(e, [1 2])", "isequal(f, [1 4])",
				"isequal(g, [5 7]) && isequal(ga, 1) && isequal(gb, 2)", "isequal(h, [1; 3])", "isequal(k, {'b'})"}},
		{"ismember", "a = ismember(3, [1 2 3]); b = ismember([1 5 2], [1 2 3]); [tf, loc] = ismember([1 5 2], [2 1]); c = ismember('fig', {'pear', 'fig'}); [t2, l2] = ismember({'fig', 'kiwi'}, {'pear', 'apple', 'fig'}); [t3, l3] = ismember([1 2; 3 4; 5 6], [3 4; 1 2], 'rows'); d = ismember([1 2; 3 4], [4 1]); e = ismember(NaN, [NaN 1]); f = ismember('b', 'abc'); [g, gi] = ismember([3 10 1], 0:9); h = ismember({'a'}, 'a');",
			[]string{"islogical(a) && a", "isequal(b, [true false true])", "isequal(loc, [2 0 1])", "c", "isequal(t2, [true false]) && isequal(l2, [3 0])",
				"isequal(t3, [true; true; false]) && isequal(l3, [2; 1; 0])", "isequal(d, [true false; false true])", "!e", "f", "isequal(g, [true false true]) && isequal(gi, [4 0 2])", "h"}},
	})
	arrRunErrors(t, []arrErrCase{
		{"unique option", "x = unique([1 2], 'bogus');", "unique: invalid option: bogus"},
		{"union nargs", "x = union([1 2]);", "Invalid call to union"},
	})
}
