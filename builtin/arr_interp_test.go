package builtin_test

import "testing"

func TestArrInterp(t *testing.T) {
	arrRun(t, []arrCase{
		{"interp1 linear", "x = [1 2 3]; y = [10 20 30]; a = interp1(x, y, [1.5 2.5]); b = interp1(x, y, [0 4]); c = interp1(x, y, [0 4], 'linear', 'extrap'); d = interp1(x, y, [0 4], 'linear', 0); e = interp1(y, [1.5 2.5]); f = interp1([3 2 1], [30 20 10], 1.5); g = interp1(x, y, [1.5; 2.5]); h = interp1(x, y', [1.5 2.5]); k = interp1(x, y, 3);",
			[]string{"isequal(a, [15 25])", "isnan(b(1)) && isnan(b(2))", "isequal(c, [0 40])", "isequal(d, [0 0])", "isequal(e, [15 25])", "f == 15", "isequal(g, [15; 25])",
				"isequal(h, [15 25])", "k == 30"}},
		{"interp1 methods", "x = [1 2 3]; y = [10 20 30]; a = interp1(x, y, [1.4 1.5 2.6], 'nearest'); b = interp1(x, y, [1.4 2 2.6], 'previous'); c = interp1(x, y, [1.4 2 2.6], 'next'); d = interp1(x, y, [0 9], 'nearest', 'extrap'); e = interp1(x, y, 1.5, '*linear');",
			[]string{"isequal(a, [10 20 30])", "isequal(b, [10 20 20])", "isequal(c, [20 20 30])", "isequal(d, [10 30])", "e == 15"}},
		{"interp1 matrix", "a = interp1([1 2 3], [10 20; 20 40; 30 60], [1.5; 2.5]); b = interp1([1 2 3], [10 20; 20 40; 30 60], 2);",
			[]string{"isequal(a, [15 30; 25 50])", "isequal(b, [20 40])"}},
		{"filter", "a = filter(1, [1 -0.5], [1 1 1]); b = filter([1 1] / 2, 1, [2 4 6 8]); [y, sf] = filter([1 1], 1, [1 2 3]); c = filter([1 1], 1, [1; 2; 3]); [y2, s2] = filter(1, [1 -0.5], [1 1], 1); d = filter(2, 2, [1 2 3]); e = filter([1 1], 1, [1 2; 3 4]); f = filter([1 1], 1, [1 2; 3 4], [], 2);",
			[]string{"isequal(a, [1 1.5 1.75])", "isequal(b, [1 3 5 7])", "isequal(y, [1 3 5]) && sf == 3", "isequal(c, [1; 3; 5])", "isequal(y2, [2 2]) && s2 == 1",
				"isequal(d, [1 2 3])", "isequal(e, [1 2; 4 6])", "isequal(f, [1 3; 3 7])"}},
		{"gradient", "a = gradient([1 4 9 16]); b = gradient([1 4 9 16], 2); [dx, dy] = gradient([1 2 4; 2 4 8]); c = gradient([1 4 9], [0 1 3]); d = gradient([1; 4; 9]); e = gradient([1 2 4; 2 4 8]);",
			[]string{"isequal(a, [3 4 6 7])", "isequal(b, [1.5 2 3 3.5])", "isequal(dx, [1 1.5 2; 2 3 4])", "isequal(dy, [1 2 4; 1 2 4])", "isequal(c, [3 8/3 2.5])",
				"isequal(d, [3; 4; 5])", "isequal(e, dx)"}},
	})
	arrRunErrors(t, []arrErrCase{
		{"interp1 spline", "y = interp1([1 2 3], [1 2 3], 2, 'spline');", "interp1: method 'spline' is not implemented"},
		{"interp1 pchip", "y = interp1([1 2 3], [1 2 3], 2, 'pchip');", "interp1: method 'pchip' is not implemented"},
	})
}
