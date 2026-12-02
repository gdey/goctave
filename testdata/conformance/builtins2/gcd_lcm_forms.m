% gcd and lcm on scalars, vectors, negatives, zero
a = gcd(12, 18)
b = gcd(-12, 18)
c = gcd(0, 5)
d = gcd(0, 0)
f = gcd([12 18 24], 6)
g = gcd([12 18], [8 27])
h = lcm(4, 6)
k = lcm([4 6], [6 9])
m = gcd(17, 5)
try, n = gcd(12, 18, 24), catch err, disp(err.message); end
try, p = lcm(4, 6, 10), catch err, disp(err.message); end
try, q = lcm(0, 5), catch err, disp(err.message); end
try, r = lcm(-4, 6), catch err, disp(err.message); end
try, s = gcd(12.5, 5), catch err, disp(err.message); end
try, t = gcd(int8(12), int8(18)), catch err, disp(err.message); end
try, class(gcd(int8(12), int8(18))), catch err, disp(err.message); end
try, u = gcd(int8(12), 18), catch err, disp(err.message); end
try, [g1, c1, d1] = gcd(12, 18), catch err, disp(err.message); end
try, v = gcd([12 18], [1 2 3]), catch err, disp(err.message); end
try, w = lcm(int16(4), int16(6)), catch err, disp(err.message); end
try, x = gcd(12), catch err, disp(err.message); end
try, y = lcm(4), catch err, disp(err.message); end
try, z = gcd(2^40, 2^20), catch err, disp(err.message); end
try, gcd('a', 2), catch err, disp(err.message); end
try, lcm(1:5, 2), catch err, disp(err.message); end
printf("done\n");
