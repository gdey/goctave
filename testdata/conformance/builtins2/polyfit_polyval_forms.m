% polyfit, polyval, roots, conv with rounded output where inexact
p = polyfit([1 2 3], [2 4 6], 1);
printf("%.6f %.6f\n", p(1), abs(p(2)));
p2 = polyfit([0 1 2], [1 2 5], 2);
printf("%.6f ", round(p2 * 1e6) / 1e6 + 0); printf("\n");
a = polyval([1 2 3], 2)
b = polyval([1 2 3], [0 1 2])
c = polyval([1 2 3], [0 1; 2 3])
try, d = polyval([], 2), catch err, disp(err.message); end
f = polyval(5, [1 2 3])
g = polyval([1 0 -1], 1i)
r = sort(real(roots([1 -3 2])));
printf("%.6f %.6f\n", r(1), r(2));
r3 = sort(real(roots([1 -6 11 -6])));
printf("%.6f ", r3); printf("\n");
try, h = roots([1 0 1]), catch err, disp(err.message); end
try, k = roots([2 -4]), catch err, disp(err.message); end
try, m = roots([0 0 1 -2]), catch err, disp(err.message); end
try, n = roots([1 2 0 0]), catch err, disp(err.message); end
try, q = roots(5), catch err, disp(err.message); end
try, s = roots([]), catch err, disp(err.message); end
try, t = roots([0 0]), catch err, disp(err.message); end
try, size(roots([1 -3 2])), catch err, disp(err.message); end
try, size(roots([1; -3; 2])), catch err, disp(err.message); end
try, u = polyval([1 2 3], []), catch err, disp(err.message); end
try, v = polyval('a', 1), catch err, disp(err.message); end
try, w = poly([1 2]), catch err, disp(err.message); end
try, x = poly(3), catch err, disp(err.message); end
try, y = poly([]), catch err, disp(err.message); end
try, z = polyval(poly([1 2 3]), [1 2 3]), catch err, disp(err.message); end
try, polyout([1 2 3]), catch err, disp(err.message); end
try, polyout([1 -2 3], 'z'), catch err, disp(err.message); end
try, polyreduce([0 0 1 2]), catch err, disp(err.message); end
try, polyaffine([1 2], [1 2]), catch err, disp(err.message); end
printf("done\n");
