% atan2 and hypot on special points (shown as multiples of pi where needed)
a = atan2(1, 1) / pi
b = atan2(-1, -1) / pi
c = atan2(0, -1) / pi
d = atan2(-0, -1) / pi
f = atan2(0, 0)
g = atan2(1, 0) / pi
h = atan2([1 -1], [1 1]) / pi
k = hypot(3, 4)
m = hypot([3 5], [4 12])
n = hypot(Inf, NaN)
p = hypot(1e200, 1e200) > 1e200
q = atan(Inf) / pi
r = atan(1) * 4 == pi
try, s = atan2(1, [1 2 3]) > 0, catch err, disp(err.message); end
try, t = atan2([1 2], [1 2 3]), catch err, disp(err.message); end
try, u = atan2(1i, 1), catch err, disp(err.message); end
try, v = hypot(3 + 4i, 0), catch err, disp(err.message); end
try, w = hypot(-3, -4), catch err, disp(err.message); end
try, x = atan2('a', 1) > 0, catch err, disp(err.message); end
try, y = hypot(int8(3), int8(4)), catch err, disp(err.message); end
try, z = atan2(single(1), 1) / single(pi), catch err, disp(err.message); end
try, class(atan2(single(1), 1)), catch err, disp(err.message); end
try, hypot(3, 4, 12), catch err, disp(err.message); end
try, atan2(1), catch err, disp(err.message); end
try, sin(pi), catch err, disp(err.message); end
try, cos(pi / 2), catch err, disp(err.message); end
try, tan(pi / 4), catch err, disp(err.message); end
try, sin(0), catch err, disp(err.message); end
try, cos(0), catch err, disp(err.message); end
try, asin(2), catch err, disp(err.message); end
try, acos(2), catch err, disp(err.message); end
try, asin(1) / pi, catch err, disp(err.message); end
try, sinh(0), catch err, disp(err.message); end
try, tanh(Inf), catch err, disp(err.message); end
try, atanh(1), catch err, disp(err.message); end
try, acosh(0), catch err, disp(err.message); end
printf("done\n");
