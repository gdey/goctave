package builtin_test

import "testing"

func TestMathElementwise(t *testing.T) {
	check(t, "sqrt", "a = sqrt(16); b = sqrt(-4); c = sqrt([4 -9]); d = sqrt(single(4)); e = sqrt([]);",
		"a == 4", "isequal(b, 2i)", "isequal(c, [2 3i])", "isa(d, 'single') && d == 2", "isequal(size(e), [0 0])")
	check(t, "exp log", "a = exp(0); b = log(1); c = log(-1); d = log(0); f = exp(1); g = log(exp(2)); h = exp(i*pi);",
		"a == 1", "b == 0", "abs(c - pi*i) < 1e-15", "d == -Inf", "f == e", "abs(g - 2) < 1e-15", "abs(h + 1) < 1e-15")
	check(t, "log variants", "a = log2(8); b = log10(1000); c = log1p(0); d = expm1(0); [f, ex] = log2(8); g = log2(-2); [f2, e2] = log2([1 0 10]);",
		"a == 3", "b == 3", "c == 0", "d == 0", "f == 0.5 && ex == 4", "abs(g - (1 + pi/log(2)*i)) < 1e-14",
		"isequal(f2, [0.5 0 0.625])", "isequal(e2, [1 0 4])")
	check(t, "trig", "a = sin(0); b = cos(0); c = tan(0); d = sec(0); f = atan(1); g = asin(1); h = acos(1); k = atan2(1, 1); m = hypot(3, 4); n = sinh(0) + cosh(0) + tanh(0); p = cot(pi/4); q = csc(pi/2);",
		"a == 0", "b == 1", "c == 0", "d == 1", "abs(f - pi/4) < 1e-15", "abs(g - pi/2) < 1e-15", "h == 0",
		"abs(k - pi/4) < 1e-15", "m == 5", "n == 1", "abs(p - 1) < 1e-15", "q == 1")
	// UNVERIFIED: sign of the imaginary part of asin/acos outside [-1, 1]
	// (the MATLAB-compatible branch is used).
	check(t, "inverse trig out of domain", "a = acos(2); b = asin(2); c = acosh(0.5); d = atanh(2); f = asinh(0); g = acosh(1); h = atanh(0);",
		"iscomplex(a) && real(a) == 0 && abs(imag(a) - 1.3169578969248166) < 1e-14",
		"abs(real(b) - pi/2) < 1e-15 && abs(imag(b) + 1.3169578969248166) < 1e-14",
		"abs(c - 1.0471975511965979i) < 1e-14", "abs(real(d) - 0.5493061443340549) < 1e-14 && abs(abs(imag(d)) - pi/2) < 1e-14",
		"f == 0", "g == 0", "h == 0")
	check(t, "mapper on integers and text", "a = sqrt(int32(4)); msg = ''; try, sqrt('a'); catch err, msg = err.message; end; m2 = ''; try, sin({1}); catch err, m2 = err.message; end",
		"isa(a, 'double') && a == 2", "isequal(msg, 'sqrt: argument must be numeric')", "isequal(m2, 'sin: not defined for cell')")
	check(t, "invalid call", "msg = ''; try, sin(1, 2); catch err, msg = err.message; end", "strncmp(msg, 'Invalid call to sin', 19)")
	check(t, "rounding", "a = round([2.5 -2.5 0.4 -0.6]); b = floor([1.5 -1.5]); c = ceil([1.5 -1.5]); d = fix([1.7 -1.7]); f = round(int8(5)); g = round(2.5 + 3.5i); h = floor(true); k = fix(single(2.7));",
		"isequal(a, [3 -3 0 -1])", "isequal(b, [1 -2])", "isequal(c, [2 -1])", "isequal(d, [1 -1])",
		"isa(f, 'int8') && f == 5", "isequal(g, 3 + 4i)", "isa(h, 'double') && h == 1", "isa(k, 'single') && k == 2")
	check(t, "abs sign", "a = abs([-3 4]); b = abs(3 + 4i); c = abs(int8(-128)); d = sign([-2 0 5]); f = sign(3 + 4i); g = sign(int16(-7)); h = abs('a'); k = abs(true);",
		"isequal(a, [3 4])", "b == 5", "c == 127 && isa(c, 'int8')", "isequal(d, [-1 0 1])", "abs(f - (0.6 + 0.8i)) < 1e-15",
		"isa(g, 'int16') && g == -1", "h == 97 && isa(h, 'double')", "k == 1 && isa(k, 'double')")
	check(t, "complex parts", "z = 3 + 4i; a = real(z); b = imag(z); c = conj(z); d = angle(1i); f = arg(-1); g = imag(5); h = real([1+2i, 3]); k = isreal(complex(1, 0)); m = complex(1, 2); n = complex([1 2], 0); p = isreal(complex(3));",
		"a == 3", "b == 4", "isequal(c, 3 - 4i)", "abs(d - pi/2) < 1e-15", "abs(f - pi) < 1e-15", "g == 0", "isequal(h, [1 3])",
		"!k", "isequal(m, 1 + 2i)", "iscomplex(n) && isequal(size(n), [1 2])", "!p")
	check(t, "deg rad", "a = deg2rad(180); b = rad2deg(pi); msg = ''; try, deg2rad(int8(1)); catch err, msg = err.message; end",
		"a == pi", "b == 180", "isequal(msg, 'deg2rad: DEG must be a floating point class (double or single)')")
	check(t, "isfinite signbit", "a = isfinite([1 Inf NaN -Inf]); b = isfinite(1 + Inf*i); c = signbit([-1 0 1]); d = isfinite('a');",
		"isequal(a, [true false false false])", "islogical(a)", "!b", "isequal(c, [true false false])", "d")
	check(t, "pow2 nextpow2", "a = pow2(3); b = pow2(3, 2); c = nextpow2(100); d = nextpow2(64); f = nextpow2(0); g = nextpow2(0.3); h = pow2([1 2 3]);",
		"a == 8", "b == 12", "c == 7", "d == 6", "f == 0", "g == -1", "isequal(h, [2 4 8])")
	check(t, "real-only", "a = realsqrt(9); b = reallog(1); c = realpow(2, 3); d = cbrt(27); f = nthroot(27, 3); g = nthroot(-8, 3); h = nthroot(32, 5); k = nthroot(16, 4); m1 = ''; try, realsqrt(-1); catch err, m1 = err.message; end; m2 = ''; try, nthroot(-4, 2); catch err, m2 = err.message; end; m3 = ''; try, realpow(-1, 0.5); catch err, m3 = err.message; end",
		"a == 3", "b == 0", "c == 8", "d == 3", "f == 3", "g == -2", "h == 2", "k == 2",
		"isequal(m1, 'realsqrt: produced complex result')", "isequal(m2, 'nthroot: N must be an odd integer if X contains negative values')",
		"isequal(m3, 'realpow: produced complex result')")
	check(t, "cast", "a = cast(3.7, 'int8'); b = cast(int8(5), 'double'); c = cast(300, 'uint8'); d = cast(65, 'char'); msg = ''; try, cast(1, 'foo'); catch err, msg = err.message; end",
		"isa(a, 'int8') && a == 4", "isa(b, 'double') && b == 5", "c == 255", "isequal(d, 'A')",
		"isequal(msg, \"cast: type conversion to 'foo' is not supported\")")
}

func TestMathSpecial(t *testing.T) {
	check(t, "gamma", "a = gamma(5); b = gamma(0.5); c = gamma(0); d = gamma(-1); f = gamma(1); g = lgamma(10); h = gammaln(1); k = gamma([1 2 3 4]);",
		"a == 24", "abs(b - sqrt(pi)) < 1e-15", "c == Inf", "d == Inf", "f == 1", "abs(g - log(362880)) < 1e-12", "h == 0", "isequal(k, [1 1 2 6])")
	check(t, "factorial nchoosek", "a = factorial(5); b = factorial([0 1 3]); c = nchoosek(5, 2); d = nchoosek(40, 20); f = nchoosek([1 2 3], 2); g = nchoosek(4, 0); h = nchoosek(int8([1 2 3 4]), 3); k = factorial(20); msg = ''; try, factorial(-1); catch err, msg = err.message; end",
		"a == 120", "isequal(b, [1 1 6])", "c == 10", "d == 137846528820", "isequal(f, [1 2; 1 3; 2 3])", "g == 1",
		"isa(h, 'int8') && isequal(h, int8([1 2 3; 1 2 4; 1 3 4; 2 3 4]))", "k == 2432902008176640000",
		"isequal(msg, 'factorial: all N must be real non-negative integers')")
	check(t, "erf beta", "a = erf(0); b = erfc(0); c = erf(Inf); d = erfinv(0); f = erfcinv(1); g = beta(2, 3); h = erf(0.5); k = erfinv(erf(0.3));",
		"a == 0", "b == 1", "c == 1", "d == 0", "f == 0", "abs(g - 1/12) < 1e-15", "abs(h - 0.5204998778130465) < 1e-15", "abs(k - 0.3) < 1e-14")
}

func TestMathModRem(t *testing.T) {
	check(t, "mod", "a = mod(5, 3); b = mod(-5, 3); c = mod(5, -3); d = mod(-5, -3); f = mod(5, 0); g = mod(5.5, 2); h = mod(-1, 3); k = mod(10, 2.5); m = mod([1 2 3 4 5], 3); n = mod(0, 5); p = mod(-0.5, 1);",
		"a == 2", "b == 1", "c == -1", "d == -2", "f == 5", "g == 1.5", "h == 2", "k == 0", "isequal(m, [1 2 0 1 2])", "n == 0", "p == 0.5")
	check(t, "rem", "a = rem(5, 3); b = rem(-5, 3); c = rem(5, -3); d = rem(-5, -3); f = rem(5, 0); g = rem(5.5, 2); h = rem(-5.5, 2); k = rem([7 -7], 4);",
		"a == 2", "b == -2", "c == 2", "d == -2", "isnan(f)", "g == 1.5", "h == -1.5", "isequal(k, [3 -3])")
	// The quotient 0.3/0.1 is within eps of 3, so the result is exactly 0.
	check(t, "mod fuzz", "a = mod(0.3, 0.1); b = rem(0.3, 0.1); c = mod(1, 0.1);", "a == 0", "b == 0", "c == 0")
	check(t, "mod classes", "a = mod(int8(-7), int8(3)); b = mod(uint8(200), 7); c = mod(int32(10), int32(0)); d = mod(single(5), 3); f = mod([5; 7], [2 3]); g = rem(int8(-7), int8(3)); h = ''; try, mod(true, 2); catch err, h = err.message; end",
		"isa(a, 'int8') && a == 2", "isa(b, 'uint8') && b == 4", "c == 10", "isa(d, 'single') && d == 2", "isequal(f, [1 2; 1 1])",
		"isa(g, 'int8') && g == -1", "isequal(h, \"mod: wrong type argument 'bool'\")")
	check(t, "idivide", "a = idivide(int32(7), int32(2)); b = idivide(int32(7), int32(2), 'ceil'); c = idivide(int32(7), int32(2), 'round'); d = idivide(int32(7), int32(2), 'floor'); f = idivide(int32(-7), int32(2)); g = idivide(int32(-7), int32(2), 'floor'); h = idivide(int32([10 20]), 3); k = idivide(int8(5), int8(0)); m1 = ''; try, idivide(7, 2); catch err, m1 = err.message; end",
		"isa(a, 'int32') && a == 3", "b == 4", "c == 4", "d == 3", "f == -4", "g == -4", "isequal(h, int32([3 6]))", "k == 127",
		"isequal(m1, 'idivide: at least one input (A or B) must be an integer type')")
}

func TestMathNumberTheory(t *testing.T) {
	check(t, "gcd lcm", "a = gcd(12, 18); b = lcm(4, 6); c = gcd([12 18], 6); d = gcd(12, 18, 8); f = lcm(2, 3, 4); g = gcd(-12, 18); h = gcd(0, 5); k = lcm(int8(4), int8(6)); msg = ''; try, gcd(1.5, 2); catch err, msg = err.message; end",
		"a == 6", "b == 12", "isequal(c, [6 6])", "d == 2", "f == 12", "g == 6", "h == 5", "isa(k, 'int8') && k == 12",
		"isequal(msg, 'gcd: all values must be integers')")
	check(t, "primes", "a = primes(20); b = primes(1); c = primes(2); d = isprime([0 1 2 3 4 5 97 100]); f = isprime(2147483647); g = isprime(9007199254740881);",
		"isequal(a, [2 3 5 7 11 13 17 19])", "isequal(size(b), [1 0])", "isequal(c, 2)",
		"isequal(d, [false false true true false true true false])", "islogical(d)", "f", "g")
	check(t, "factor", "a = factor(60); [p, n] = factor(360); b = factor(1); c = factor(97); d = factor(uint8(12)); f = factor(2147483646);",
		"isequal(a, [2 2 3 5])", "isequal(p, [2 3 5])", "isequal(n, [3 2 1])", "isequal(b, 1)", "isequal(c, 97)",
		"isa(d, 'uint8') && isequal(d, uint8([2 2 3]))", "isequal(f, [2 3 3 7 11 31 151 331])")
	check(t, "bits", "a = bitand(12, 10); b = bitor(12, 10); c = bitxor(12, 10); d = bitshift(1, 3); f = bitshift(16, -2); g = bitand(uint8(255), uint8(15)); h = bitshift(uint8(255), 1); k = bitand([1 2 3], 1); m = bitor(uint8(1), 2);",
		"a == 8", "b == 14", "c == 6", "d == 8", "f == 4", "isa(g, 'uint8') && g == 15", "h == 254", "isequal(k, [1 0 1])",
		"isa(m, 'uint8') && m == 3")
}
