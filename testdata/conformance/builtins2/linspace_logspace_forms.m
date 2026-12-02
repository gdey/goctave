% linspace and logspace endpoints and counts
a = linspace(0, 1, 5)
b = linspace(1, 10, 4)
c = linspace(5, 1, 5)
d = linspace(0, 1, 1)
f = linspace(0, 1, 2)
g = linspace(0, 1, 0)
h = size(linspace(0, 1))
k = logspace(0, 2, 3)
m = logspace(0, 3, 4)
n = logspace(1, 0, 2)
try, p = linspace(0, 1, -1), catch err, disp(err.message); end
try, q = linspace(0, 1, 2.5), catch err, disp(err.message); end
try, r = linspace([1; 2], [3; 4], 3), catch err, disp(err.message); end
try, s = linspace(1, 1, 3), catch err, disp(err.message); end
try, t = size(logspace(0, 1)), catch err, disp(err.message); end
try, u = logspace(0, pi, 3), catch err, disp(err.message); end
try, v = linspace(0, 1, 3)', catch err, disp(err.message); end
try, w = linspace(-1, 1, 5), catch err, disp(err.message); end
try, x = class(linspace(single(0), 1, 3)), catch err, disp(err.message); end
try, y = linspace(0, 1 + 1i, 3), catch err, disp(err.message); end
try, z = linspace(1, Inf, 3), catch err, disp(err.message); end
try, linspace(0, 1, 11)(end) == 1, catch err, disp(err.message); end
try, linspace(0, 0.3, 4) == [0 0.1 0.2 0.3], catch err, disp(err.message); end
printf("done\n");
