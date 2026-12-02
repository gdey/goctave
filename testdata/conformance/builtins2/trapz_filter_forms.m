% trapz, cumtrapz, filter small exact cases
a = trapz([1 2 3])
b = trapz([1 2 3], [1 4 9])
c = trapz([0 2 4], [1 1 1])
d = cumtrapz([1 2 3])
f = cumtrapz([0 1 2], [0 1 4])
g = trapz([1 2; 3 4])
h = trapz([1 2; 3 4], 2)
k = filter(1, [1 -0.5], [1 1 1])
m = filter([1 1] / 2, 1, [2 4 6 8])
n = filter(1, 1, [1 2 3])
p = filter([1 -1], 1, [1 4 9 16])
try, q = trapz([]), catch err, disp(err.message); end
try, r = trapz(5), catch err, disp(err.message); end
try, s = trapz([1; 2; 3]), catch err, disp(err.message); end
try, t = cumtrapz([1 2; 3 4]), catch err, disp(err.message); end
try, u = cumtrapz([1 2; 3 4], 2), catch err, disp(err.message); end
try, v = trapz([1 2 3], [1 2]), catch err, disp(err.message); end
try, w = filter(2, 4, [1 2 3]), catch err, disp(err.message); end
try, x = filter(1, [0 1], [1 2 3]), catch err, disp(err.message); end
try, [y, zf] = filter(1, [1 -0.5], [1 1 1]), catch err, disp(err.message); end
try, z = filter(1, [1 -0.5], [1 1 1], 1), catch err, disp(err.message); end
try, filter([1 2 3], 1, [1 0 0 0 0]), catch err, disp(err.message); end
try, filter(1, 1, []), catch err, disp(err.message); end
try, filter(1, 1, [1; 2; 3]), catch err, disp(err.message); end
try, filter([], 1, [1 2]), catch err, disp(err.message); end
try, filter(1, [], [1 2]), catch err, disp(err.message); end
try, filter(1, 1, [1 2; 3 4]), catch err, disp(err.message); end
try, filter(1, 1, [1 2; 3 4], [], 2), catch err, disp(err.message); end
try, cumsum([1 2 3]) == filter(1, [1 -1], [1 2 3]), catch err, disp(err.message); end
try, trapz([0 1], [0 1; 1 2]), catch err, disp(err.message); end
try, trapz(single([1 2 3])), catch err, disp(err.message); end
printf("done\n");
