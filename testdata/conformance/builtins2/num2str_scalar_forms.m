% num2str on scalars of many magnitudes and kinds
try, a = num2str(5), catch err, disp(err.message); end
try, b = num2str(-5), catch err, disp(err.message); end
try, c = num2str(1.5), catch err, disp(err.message); end
try, d = num2str(pi), catch err, disp(err.message); end
try, f = num2str(123456789), catch err, disp(err.message); end
try, g = num2str(1234567890123), catch err, disp(err.message); end
try, h = num2str(1e10), catch err, disp(err.message); end
try, k = num2str(1e15), catch err, disp(err.message); end
try, m = num2str(1e16), catch err, disp(err.message); end
try, n = num2str(1e-5), catch err, disp(err.message); end
try, p = num2str(0.1), catch err, disp(err.message); end
try, q = num2str(1/3), catch err, disp(err.message); end
try, r = num2str(123.456), catch err, disp(err.message); end
try, s = num2str(123456.789), catch err, disp(err.message); end
try, t = num2str(0.000012345), catch err, disp(err.message); end
try, u = num2str(99999.5), catch err, disp(err.message); end
try, v = num2str(1.23456789e-7), catch err, disp(err.message); end
try, w = num2str(100000.5), catch err, disp(err.message); end
try, x = num2str(-0), catch err, disp(err.message); end
try, y = num2str(1e100), catch err, disp(err.message); end
try, z = num2str(2^53), catch err, disp(err.message); end
try, num2str(Inf), catch err, disp(err.message); end
try, num2str(-Inf), catch err, disp(err.message); end
try, num2str(NaN), catch err, disp(err.message); end
try, num2str(NA), catch err, disp(err.message); end
try, num2str(true), catch err, disp(err.message); end
try, num2str(false), catch err, disp(err.message); end
try, num2str(int8(-5)), catch err, disp(err.message); end
try, num2str(uint8(200)), catch err, disp(err.message); end
try, num2str(single(pi)), catch err, disp(err.message); end
try, num2str(single(1e10)), catch err, disp(err.message); end
try, num2str(3 + 4i), catch err, disp(err.message); end
try, num2str(1.5 - 2.5i), catch err, disp(err.message); end
try, num2str(1i), catch err, disp(err.message); end
try, num2str('abc'), catch err, disp(err.message); end
try, num2str(''), catch err, disp(err.message); end
try, num2str([]), catch err, disp(err.message); end
try, num2str(1.23456789, 4), catch err, disp(err.message); end
try, num2str(pi, 10), catch err, disp(err.message); end
try, num2str(pi, 0), catch err, disp(err.message); end
try, num2str(1234.5678, 2), catch err, disp(err.message); end
try, num2str(0.5, 10), catch err, disp(err.message); end
try, num2str(intmax('int64')), catch err, disp(err.message); end
try, num2str(1e5), catch err, disp(err.message); end
try, num2str(123456), catch err, disp(err.message); end
try, num2str(1.0000001), catch err, disp(err.message); end
try, num2str(realmax), catch err, disp(err.message); end
try, num2str(eps), catch err, disp(err.message); end
printf("done\n");
