% max and min with NaN and complex values
a = max([1 NaN 3])
b = min([1 NaN 3])
c = max([NaN NaN])
[m, i] = max([NaN 2 NaN 5])
[m, i] = min([NaN 2 NaN 5])
[m, i] = max([NaN NaN])
d = max(NaN, 1)
f = max([1 NaN], [NaN NaN])
g = min(NaN, [1 2])
h = max([Inf -Inf NaN])
k = min([Inf -Inf NaN])
m2 = max([1 NaN; NaN NaN])
z = [1+1i, -2, 0.5i, 1-1i];
n = max(z)
p = min(z)
[m, i] = max(z)
[m, i] = min(z)
try, q = max([3 -4i]), catch err, disp(err.message); end
try, r = max(-5, 3i), catch err, disp(err.message); end
try, s = max([1+1i 1-1i]), catch err, disp(err.message); end
try, [m, i] = max([1+1i 1-1i]), catch err, disp(err.message); end
try, t = min([1+1i 1-1i]), catch err, disp(err.message); end
try, u = max([-1 1i]), catch err, disp(err.message); end
try, v = max(complex(2, 0), 1), catch err, disp(err.message); end
try, w = max([NaN 1+1i]), catch err, disp(err.message); end
try, x = max([]), catch err, disp(err.message); end
try, y = min(zeros(1, 0)), catch err, disp(err.message); end
try, size(max(zeros(0, 3), [], 2)), catch err, disp(err.message); end
printf("done\n");
