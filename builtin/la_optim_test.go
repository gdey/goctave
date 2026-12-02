package builtin_test

import "testing"

func TestLaFzero(t *testing.T) {
	check(t, "bracket", "[x, fval, info] = fzero(@(x) x^2 - 2, [0 2]); y = fzero(@cos, [1 2]); z = fzero(@(x) x - 1, [1 5]);",
		"abs(x - sqrt(2)) < 1e-14", "abs(fval) < 1e-14", "info == 1", "abs(y - pi/2) < 1e-14", "z == 1")
	check(t, "start point", "x = fzero(@cos, 1); y = fzero(@(x) x^3 - 8, 5); z = fzero('sin', 3); w = fzero(@(x) exp(x) - 1, 0);",
		"abs(x - pi/2) < 1e-13", "abs(y - 2) < 1e-13", "abs(z - pi) < 1e-13", "w == 0")
	check(t, "options and output", "[x, fv, info, out] = fzero(@(x) x^2 - 2, [0 2], optimset('TolX', 1e-3));",
		"abs(x - sqrt(2)) < 1e-2", "isstruct(out)", "out.funcCount >= out.iterations", "info == 1")
	laErrTable(t, [][2]string{
		{"fzero(@(x) x^2 + 1, [0 2])", "fzero: not a valid initial bracketing"},
		{"fzero(@(x) x^2 + 1, 1)", "fzero: not a valid initial bracketing"},
		{"fzero(@sin)", "Invalid call to fzero"},
		{"fzero(5, 1)", "fzero: FCN must be a function handle or a function name"},
	})
}

func TestLaMinimisers(t *testing.T) {
	check(t, "fminbnd", "[x, fval, info] = fminbnd(@(x) (x - 2)^2 + 1, 0, 5); y = fminbnd(@cos, 3, 4); z = fminbnd(@(x) x, 1, 2);",
		"abs(x - 2) < 1e-4", "abs(fval - 1) < 1e-8", "info == 1", "abs(y - pi) < 1e-4", "abs(z - 1) < 1e-3")
	check(t, "fminsearch", "[x, fval, flag] = fminsearch(@(x) (x(1) - 1)^2 + (x(2) - 2)^2, [0 0]); y = fminsearch(@(x) (x - 3)^2, 1); c = fminsearch(@(x) sum((x - [1; 2; 3]).^2), [0; 0; 0]);",
		"isequal(size(x), [1 2])", "norm(x - [1 2]) < 1e-3", "fval < 1e-6", "flag == 1", "abs(y - 3) < 1e-3",
		"isequal(size(c), [3 1])", "norm(c - [1; 2; 3]) < 1e-3")
	check(t, "fminsearch rosenbrock", "o = optimset('TolX', 1e-8, 'TolFun', 1e-8, 'MaxIter', 2000, 'MaxFunEvals', 4000); x = fminsearch(@(x) 100*(x(2) - x(1)^2)^2 + (1 - x(1))^2, [-1.2 1], o);",
		"norm(x - [1 1]) < 1e-5")
	check(t, "fsolve", "[x, fval, info] = fsolve(@(x) [x(1)^2 + x(2)^2 - 4; x(1) - x(2)], [1; 1]); y = fsolve(@(x) x^2 - 2, 1); [z, fz] = fsolve(@(x) [x(1) + x(2) - 3, x(1) - x(2) - 1], [0 0]);",
		"norm(x - [sqrt(2); sqrt(2)]) < 1e-8", "norm(fval) < 1e-8", "info == 1", "abs(y - sqrt(2)) < 1e-8",
		"isequal(size(z), [1 2])", "norm(z - [2 1]) < 1e-8", "isequal(size(fz), [1 2])")
	check(t, "fsolve user jacobian", "function [f, J] = fj(x), f = x^3 - 8; J = 3*x^2; end\nx = fsolve(@fj, 3, optimset('Jacobian', 'on'));",
		"abs(x - 2) < 1e-8")
	laErrTable(t, [][2]string{
		{"fminbnd(@sin, 2, 1)", "fminbnd: the lower bound is greater than the upper one"},
		{"fminsearch(@sin)", "Invalid call to fminsearch"},
	})
}

func TestLaOptions(t *testing.T) {
	check(t, "optimset", "o = optimset('tolx', 1e-3, 'MaxIter', 5); o2 = optimset(o, 'TolFun', 1); a = optimget(o, 'TolX'); b = optimget(o, 'TolFun', 7); c = optimget(o, 'TolFun'); e = optimset();",
		"isfield(o, 'TolX') && o.TolX == 1e-3", "o.MaxIter == 5", "o2.TolFun == 1 && o2.TolX == 1e-3", "a == 1e-3", "b == 7", "isempty(c)",
		"isstruct(e)")
	check(t, "odeset", "o = odeset('reltol', 1e-5, 'MaxStep', 0.1); o2 = odeset(o, 'AbsTol', 1e-9); a = odeget(o, 'RelTol'); b = odeget(o, 'AbsTol', 3); c = odeget(o2, 'AbsTol');",
		"o.RelTol == 1e-5", "o.MaxStep == 0.1", "isempty(o.AbsTol)", "isfield(o, 'InitialStep')", "o2.RelTol == 1e-5 && o2.AbsTol == 1e-9",
		"a == 1e-5", "b == 3", "c == 1e-9")
	laErrTable(t, [][2]string{
		{"optimset('TolX')", "optimset: PARAM/VALUE arguments must occur in pairs"},
	})
}

func TestLaQuadrature(t *testing.T) {
	check(t, "quad", "a = quad(@(x) x.^2, 0, 1); [b, ier, nfev, err] = quad(@sin, 0, pi); c = quad(@(x) x, 1, 0); d = quad(@(x) exp(-x), 0, Inf); f = quad('cos', 0, pi/2);",
		"abs(a - 1/3) < 1e-12", "abs(b - 2) < 1e-12", "ier == 0", "nfev > 0", "err < 1e-6", "abs(c + 0.5) < 1e-13", "abs(d - 1) < 1e-8",
		"abs(f - 1) < 1e-12")
	check(t, "quadgk", "[q, err] = quadgk(@(x) exp(-x.^2), -Inf, Inf); a = quadgk(@(x) 1./sqrt(x), 0, 1); b = quadgk(@(x) x.^3, 0, 2, 'RelTol', 1e-10, 'AbsTol', 1e-12); c = quadgk(@(x) 1./x.^2, -Inf, -1); d = quadgk(@(x) abs(x - 1), 0, 3, 'Waypoints', 1);",
		"abs(q - sqrt(pi)) < 1e-8", "err >= 0 && err < 1e-4", "abs(a - 2) < 1e-6", "abs(b - 4) < 1e-12", "abs(c - 1) < 1e-8",
		"abs(d - 2.5) < 1e-10")
	check(t, "integral", "a = integral(@(x) 1./x, 1, e); b = integral(@sin, 0, pi); c = integral(@(x) [x; 2*x], 0, 1, 'ArrayValued', true); d = integral(@(x) x.^2, 0, 3, 'RelTol', 1e-12); f = integral(@(x) x, 2, 2);",
		"abs(a - 1) < 1e-10", "abs(b - 2) < 1e-10", "isequal(size(c), [2 1])", "norm(c - [0.5; 1]) < 1e-12", "abs(d - 9) < 1e-11", "f == 0")
	check(t, "quadv", "[q, nfev] = quadv(@(x) [x x^2], 0, 1); s = quadv(@(x) x^2, 0, 3);",
		"isequal(size(q), [1 2])", "norm(q - [1/2 1/3]) < 1e-10", "nfev > 0", "abs(s - 9) < 1e-10")
	// A tight tolerance on a high-degree polynomial: wrong entries in the
	// Gauss-Kronrod node or weight tables would leave a visible error.
	check(t, "rule exactness", "a = quad(@(x) x.^22, -1, 1, [1e-300 1e-15]);", "abs(a - 2/23) < 1e-15")
	laErrTable(t, [][2]string{
		{"quad(@sin, 0)", "Invalid call to quad"},
		{"quadgk(@sin, 0, 1, 'Bogus', 1)", "quadgk: unknown property 'bogus'"},
		{"integral(5, 0, 1)", "integral: FCN must be a function handle or a function name"},
	})
}

func TestLaOde(t *testing.T) {
	check(t, "decay", "[t, y] = ode45(@(t, y) -y, [0 1], 1);",
		"iscolumn(t)", "isequal(size(y), [numel(t) 1])", "t(1) == 0", "t(end) == 1", "y(1) == 1", "abs(y(end) - exp(-1)) < 1e-4",
		"all(diff(t) > 0)", "max(abs(y - exp(-t))) < 1e-3")
	check(t, "requested times", "[t, y] = ode45(@(t, y) -y, [0 0.5 1], 1, odeset('RelTol', 1e-8, 'AbsTol', 1e-10));",
		"isequal(t, [0; 0.5; 1])", "norm(y - exp(-t)) < 1e-7")
	check(t, "system", "[t, y] = ode45(@(t, y) [y(2); -y(1)], [0 pi], [0 1], odeset('RelTol', 1e-6));",
		"columns(y) == 2", "norm(y(end, :) - [0 -1]) < 1e-4", "max(abs(y(:, 1) - sin(t))) < 1e-4")
	check(t, "backward and extra args", "[t, y] = ode45(@(t, y) y, [1 0], 1); [t2, y2] = ode45(@(t, y, k) -k*y, [0 1], 1, odeset(), 2);",
		"t(end) == 0", "abs(y(end) - exp(-1)) < 1e-3", "abs(y2(end) - exp(-2)) < 1e-3")
	check(t, "options", "[t, y] = ode45(@(t, y) -y, [0 1], 1, odeset('MaxStep', 0.01)); [t2, y2] = ode45(@(t, y) -y, [0 1], 1, odeset('InitialStep', 1e-3));",
		"max(diff(t)) <= 0.01 + 1e-12", "numel(t) >= 101", "abs(t2(2) - 1e-3) < 1e-12")
	check(t, "ode23", "[t, y] = ode23(@(t, y) -y, [0 1], 1); [t2, y2] = ode23(@(t, y) 2*t, [0 1 2], 0);",
		"abs(y(end) - exp(-1)) < 1e-3", "isequal(t2, [0; 1; 2])", "norm(y2 - [0; 1; 4]) < 1e-6")
	// UNVERIFIED: field layout of the one-output solution structure.
	check(t, "solution struct", "sol = ode45(@(t, y) [y(2); -y(1)], [0 1], [0 1]);",
		"isrow(sol.x)", "isequal(size(sol.y), [2 numel(sol.x)])", "strcmp(sol.solver, 'ode45')")
	laErrTable(t, [][2]string{
		{"ode45(@(t, y) -y, 1, 1)", "ode45: TRANGE must be a numeric vector with at least two elements"},
		{"ode45(@(t, y) -y, [0 1 0.5], 1)", "ode45: TRANGE must be strictly monotonic"},
		{"ode45(@(t, y) [1; 2], [0 1], 1)", "ode45: the derivative function must return a vector of 1 elements (got 2)"},
		{"ode45(@(t, y) -y, [0 1])", "Invalid call to ode45"},
	})
}
