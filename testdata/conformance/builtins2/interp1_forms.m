% interp1 small exact cases
x = [1 2 3]; y = [10 20 40];
try, a = interp1(x, y, 2.5), catch err, disp(err.message); end
try, b = interp1(x, y, [1 1.5 3]), catch err, disp(err.message); end
try, c = interp1(x, y, 0), catch err, disp(err.message); end
try, d = interp1(x, y, 4), catch err, disp(err.message); end
try, f = interp1(x, y, 4, 'linear', 'extrap'), catch err, disp(err.message); end
try, g = interp1(x, y, 4, 'linear', 0), catch err, disp(err.message); end
try, h = interp1(x, y, 2.4, 'nearest'), catch err, disp(err.message); end
try, k = interp1(x, y, 2.5, 'nearest'), catch err, disp(err.message); end
try, m = interp1(x, y, 2.6, 'previous'), catch err, disp(err.message); end
try, n = interp1(x, y, 2.4, 'next'), catch err, disp(err.message); end
try, p = interp1(y, 2), catch err, disp(err.message); end
try, q = interp1(y, 1.5), catch err, disp(err.message); end
try, r = interp1(x, y, [1.5; 2.5]), catch err, disp(err.message); end
try, s = interp1(x', y', [1.5 2.5]), catch err, disp(err.message); end
try, t = interp1([3 2 1], [40 20 10], 2.5), catch err, disp(err.message); end
try, u = interp1(x, [y; 2 * y]', 1.5), catch err, disp(err.message); end
try, v = interp1(x, y, NaN), catch err, disp(err.message); end
try, w = interp1(x, y, []), catch err, disp(err.message); end
try, z = interp1([1 1 2], [1 2 3], 1.5), catch err, disp(err.message); end
try, interp1(x, y, 2.5, 'bogus'), catch err, disp(err.message); end
try, interp1(x, [1 2], 1.5), catch err, disp(err.message); end
try, interp1(x, y, 2, 'linear'), catch err, disp(err.message); end
try, interp1(x, y, 2.5, 'LINEAR'), catch err, disp(err.message); end
try, interp1(1, 5, 1), catch err, disp(err.message); end
printf("done\n");
