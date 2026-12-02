% histc and lookup small cases
try, a = histc([1 2 2 3 5], 1:5), catch err, disp(err.message); end
try, b = histc([1 2 2 3 5], [0 2 4]), catch err, disp(err.message); end
try, c = histc([1 2 2 3 5], [0 2 4 6]), catch err, disp(err.message); end
try, [n, idx] = histc([1 2 2 3 5], [0 2 4]), catch err, disp(err.message); end
try, d = histc([1; 2; 2], 1:3), catch err, disp(err.message); end
try, f = histc([], 1:3), catch err, disp(err.message); end
try, g = histc([0.5 1.5], [1 2]), catch err, disp(err.message); end
try, h = histc([1 2 3], [1 2 3]), catch err, disp(err.message); end
try, k = histc([1 2; 3 4], 1:4), catch err, disp(err.message); end
try, m = histc([1 2 3], [3 2 1]), catch err, disp(err.message); end
try, p = lookup([1 2 3], 2.5), catch err, disp(err.message); end
try, q = lookup([1 2 3], [0 1 2.5 3 4]), catch err, disp(err.message); end
try, r = lookup([1 2 3], 2), catch err, disp(err.message); end
try, s = lookup([3 2 1], 2.5), catch err, disp(err.message); end
try, t = lookup([1 2 3], [0 4], 'l'), catch err, disp(err.message); end
try, u = lookup([1 2 3], [0 4], 'r'), catch err, disp(err.message); end
try, v = lookup([1 2 3], [0 4], 'lr'), catch err, disp(err.message); end
try, w = lookup({'a', 'c', 'e'}, 'd'), catch err, disp(err.message); end
try, x = lookup({'a', 'c', 'e'}, {'a', 'b', 'f'}), catch err, disp(err.message); end
try, y = lookup([1 2 3], 2, 'm'), catch err, disp(err.message); end
try, z = lookup([1 2 3], 2.5, 'b'), catch err, disp(err.message); end
try, lookup([], 1), catch err, disp(err.message); end
try, lookup([1 2 3], []), catch err, disp(err.message); end
try, cumsum(histc([1 2 2 3 5], 1:5)), catch err, disp(err.message); end
printf("done\n");
