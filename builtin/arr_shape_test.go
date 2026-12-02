package builtin_test

import "testing"

func TestArrShape(t *testing.T) {
	arrRun(t, []arrCase{
		{"reshape", "r = reshape(1:6, 2, 3); a = reshape(1:6, [], 2); b = reshape(1:6, 3, []); c = reshape(1:6, [2 3]); d = reshape(r, 1, 6); e = reshape('abcdef', 2, 3); f = reshape({1, 2, 3, 4}, 2, 2); g = reshape(1:8, 2, 2, 2); h = reshape(int8(1:4), 2, 2); k = reshape([], 0, 3); s(4).a = 1; s = reshape(s, 2, 2);",
			[]string{"isequal(r, [1 3 5; 2 4 6])", "isequal(size(a), [3 2])", "isequal(size(b), [3 2])", "isequal(c, r)", "isequal(d, 1:6)",
				"ischar(e) && isequal(e, ['ace'; 'bdf'])", "iscell(f) && f{1, 2} == 3", "isequal(size(g), [2 2 2]) && g(1, 2, 2) == 7", "isa(h, 'int8')",
				"isequal(size(k), [0 3])", "isstruct(s) && isequal(size(s), [2 2])"}},
		{"squeeze permute", "x = reshape(1:6, 1, 2, 3); p = permute(x, [3 2 1]); q = ipermute(p, [3 2 1]); s = squeeze(ones(1, 1, 3)); u = squeeze(ones(2, 1, 3)); v = permute([1 2; 3 4], [2 1]); w = permute({1, 2}, [2 1]);",
			[]string{"isequal(size(p), [3 2])", "isequal(p, [1 2; 3 4; 5 6])", "isequal(q, x)", "isequal(size(s), [3 1])", "isequal(size(u), [2 3])",
				"isequal(v, [1 3; 2 4])", "iscell(w) && isequal(size(w), [2 1])"}},
		{"flips", "A = [1 2; 3 4; 5 6]; a = fliplr([1 2 3]); b = flipud([1; 2]); c = fliplr(A); d = flipud(A); e = flip([1 2 3]); f = flip(A); g = flip(A, 2); h = fliplr('abc'); k = fliplr({1, 'a'}); m = flip(reshape(1:8, 2, 2, 2), 3); n = flip([1 2 3], 1);",
			[]string{"isequal(a, [3 2 1])", "isequal(b, [2; 1])", "isequal(c, [2 1; 4 3; 6 5])", "isequal(d, [5 6; 3 4; 1 2])", "isequal(e, [3 2 1])",
				"isequal(f, d)", "isequal(g, c)", "ischar(h) && isequal(h, 'cba')", "iscell(k) && isequal(k{1}, 'a')", "m(1, 1, 1) == 5 && m(2, 2, 2) == 4",
				"isequal(n, [1 2 3])"}},
		{"rot90", "A = [1 2; 3 4]; a = rot90(A); b = rot90(A, 2); c = rot90(A, 3); d = rot90(A, -1); e = rot90([1 2 3]); f = rot90(A, 4); g = rot90([1 2 3; 4 5 6]);",
			[]string{"isequal(a, [2 4; 1 3])", "isequal(b, [4 3; 2 1])", "isequal(c, [3 1; 4 2])", "isequal(d, c)", "isequal(e, [3; 2; 1])", "isequal(f, A)",
				"isequal(g, [3 6; 2 5; 1 4])"}},
		{"circshift", "A = [1 2; 3 4; 5 6]; a = circshift(1:5, 2); b = circshift(1:5, -1); c = circshift(A, 1); d = circshift(A, 1, 2); e = circshift(A, [1 1]); f = circshift(1:5, 7); g = circshift('abcd', 1); h = circshift([], 1); k = circshift([1; 2; 3], 1);",
			[]string{"isequal(a, [4 5 1 2 3])", "isequal(b, [2 3 4 5 1])", "isequal(c, [5 6; 1 2; 3 4])", "isequal(d, [2 1; 4 3; 6 5])", "isequal(e, [6 5; 2 1; 4 3])",
				"isequal(f, a)", "isequal(g, 'dabc')", "isempty(h)", "isequal(k, [3; 1; 2])"}},
		{"size_equal nnz", "a = size_equal([1 2], [3 4]); b = size_equal([1 2], [3; 4]); c = size_equal([1 2], [3 4], [5 6]); d = nnz([1 0 2 0]); e = nnz([]); f = nnz([true false; true true]); g = size_equal(1); h = nnz('a');",
			[]string{"a", "!b", "c", "d == 2", "e == 0", "f == 3", "g", "h == 1"}},
		{"sub2ind", "a = sub2ind([3 4], 2, 3); b = sub2ind([3 4], [1 3], [1 4]); c = sub2ind([2 3 4], 2, 3, 4); d = sub2ind([2 3 4], 2, 5); e = sub2ind([3 4], [1; 2], [2; 2]); f = sub2ind([3 4], 7);",
			[]string{"a == 8", "isequal(b, [1 12])", "c == 24", "d == 10", "isequal(e, [4; 5])", "f == 7"}},
		{"ind2sub", "[r, c] = ind2sub([3 4], 8); [R, C] = ind2sub([2 3], 1:6); [a, b, d] = ind2sub([2 3 4], 10); [p, q] = ind2sub([2 3 4], 10); k = ind2sub([3 4], 5); [x, y, z] = ind2sub([3 4], 8);",
			[]string{"r == 2 && c == 3", "isequal(R, [1 2 1 2 1 2])", "isequal(C, [1 1 2 2 3 3])", "a == 2 && b == 2 && d == 2", "p == 2 && q == 5", "k == 5",
				"x == 2 && y == 3 && z == 1"}},
		{"common_size", "[e, a, b] = common_size([1 2; 3 4], 5); [f, c, d] = common_size([1 2], [1; 2]);",
			[]string{"e == 0", "isequal(b, [5 5; 5 5])", "isequal(a, [1 2; 3 4])", "f == 1", "isequal(c, [1 2]) && isequal(d, [1; 2])"}},
	})
	arrRunErrors(t, []arrErrCase{
		{"reshape mismatch", "x = reshape(1:6, 4, 2);", "reshape: can't reshape 1x6 array to 4x2 array"},
		{"reshape matrix mismatch", "x = reshape(ones(2, 3), 5, 1);", "reshape: can't reshape 2x3 array to 5x1 array"},
		{"reshape hole", "x = reshape(1:6, 4, []);", "reshape: SIZE is not divisible by the product of known dimensions (= 4)"},
		{"reshape nargs", "x = reshape(1:6);", "Invalid call to reshape"},
		{"sub2ind range", "x = sub2ind([3 4], 4, 1);", "index (4,_): out of bound 3 (dimensions are 3x4)"},
		{"sub2ind range 2", "x = sub2ind([3 4], 1, 5);", "index (_,5): out of bound 4 (dimensions are 3x4)"},
		{"sub2ind size", "x = sub2ind([3 4], [1 2], 1);", "sub2ind: all subscripts must be of the same size"},
		{"ind2sub zero", "[r, c] = ind2sub([3 4], 0);", "ind2sub: invalid index index 0: subscripts must be either integers 1 to (2^63)-1 or logicals"},
		{"permute bad", "x = permute([1 2; 3 4], [1 1]);", "permute: permutation vector cannot contain identical elements"},
	})
}

func TestArrSearch(t *testing.T) {
	arrRun(t, []arrCase{
		{"find", "v = [0 3 0 5 7]; a = find(v); b = find(v, 1); c = find(v, 2); d = find(v, 1, 'last'); e = find([0; 1; 1]); f = find([0 1; 2 0]); g = find(v, 2, 'last'); h = find('a'); k = find([true false true]);",
			[]string{"isequal(a, [2 4 5])", "b == 2", "isequal(c, [2 4])", "d == 5", "isequal(e, [2; 3])", "isequal(f, [2; 3])", "isequal(g, [4 5])", "h == 1",
				"isequal(k, [1 3])"}},
		{"find shapes", "a = size(find([0 0 0])); b = size(find([0; 0])); c = size(find(zeros(0, 0))); d = size(find(0)); e = size(find(zeros(2, 2))); f = size(find(zeros(1, 0))); g = size(find(ones(2, 2))); h = size(find(5)); k = size(find(zeros(0, 3)));",
			[]string{"isequal(a, [1 0])", "isequal(b, [0 1])", "isequal(c, [0 0])", "isequal(d, [0 0])", "isequal(e, [0 1])", "isequal(f, [1 0])",
				"isequal(g, [4 1])", "isequal(h, [1 1])", "isequal(k, [0 1])"}},
		{"find outputs", "[r, c] = find([0 1; 2 0]); [R, C, V] = find([0 1; 2 0]); [p, q, w] = find(int8([0 7 0 9])); [x, y] = find(reshape([0 0 0 0 0 1 0 0], 2, 2, 2));",
			[]string{"isequal(r, [2; 1]) && isequal(c, [1; 2])", "isequal(V, [2; 1])", "isequal(p, [1 1]) && isequal(q, [2 4])", "isa(w, 'int8') && isequal(w, int8([7 9]))",
				"x == 2 && y == 3"}},
		{"lookup", "a = lookup([1 2 3], [0.5 1 2.5 4]); b = lookup([1 2 3], [0 2 5], 'm'); c = lookup([1 2 3], [0 2 5], 'b'); d = lookup([1 2 3], [0 5], 'lr'); e = lookup([3 2 1], [2.5 0]);",
			[]string{"isequal(a, [0 1 2 3])", "isequal(b, [0 2 0])", "islogical(c) && isequal(c, [false true false])", "isequal(d, [1 2])", "isequal(e, [1 3])"}},
	})
	arrRunErrors(t, []arrErrCase{
		{"find direction", "x = find([1 2], 1, 'middle');", `find: DIRECTION must be "first" or "last"`},
		{"find n", "x = find([1 2], -1);", "find: N must be a non-negative integer"},
	})
}
