% num2str with printf-style formats and precisions
try, a = num2str(pi, '%f'), catch err, disp(err.message); end
try, b = num2str(pi, '%10.4f'), catch err, disp(err.message); end
try, c = num2str(pi, '%e'), catch err, disp(err.message); end
try, d = num2str(pi, '%g'), catch err, disp(err.message); end
try, f = num2str(42, '%5d'), catch err, disp(err.message); end
try, g = num2str(42, '%-5d|'), catch err, disp(err.message); end
try, h = num2str(42, '%x'), catch err, disp(err.message); end
try, k = num2str(3.7, '%d'), catch err, disp(err.message); end
try, m = num2str(pi, 'value: %f units'), catch err, disp(err.message); end
try, n = num2str([1.5 2.5], '%f '), catch err, disp(err.message); end
try, p = num2str([1.5 2.5; 3.5 4.5], '%4.1f'), catch err, disp(err.message); end
try, q = num2str('abc', '%d'), catch err, disp(err.message); end
try, r = double(num2str(5, '%s')), catch err, disp(err.message); end
try, s = num2str(pi, 8), catch err, disp(err.message); end
try, t = num2str(pi, 20), catch err, disp(err.message); end
try, u = num2str(123456789, 4), catch err, disp(err.message); end
try, v = num2str(0.000123456, 3), catch err, disp(err.message); end
try, w = num2str([pi; 100 * pi], 4), catch err, disp(err.message); end
try, x = num2str(1e10, 3), catch err, disp(err.message); end
try, y = num2str(-pi, 4), catch err, disp(err.message); end
try, z = num2str(pi, 1), catch err, disp(err.message); end
try, num2str(1 + 2i, '%d'), catch err, disp(err.message); end
try, num2str(pi, -1), catch err, disp(err.message); end
try, num2str(pi, 2.5), catch err, disp(err.message); end
try, num2str(pi, [1 2]), catch err, disp(err.message); end
try, num2str(7, '%05.1f'), catch err, disp(err.message); end
try, num2str(true, '%d'), catch err, disp(err.message); end
try, num2str(int8(5), '%f'), catch err, disp(err.message); end
try, num2str(1.5, '%d'), catch err, disp(err.message); end
try, num2str(1e10, '%d'), catch err, disp(err.message); end
try, num2str(2^53, '%d'), catch err, disp(err.message); end
try, num2str(pi, '%s'), catch err, disp(err.message); end
try, num2str([65 66], '%c'), catch err, disp(err.message); end
printf("done\n");
