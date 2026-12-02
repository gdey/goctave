% cumsum and cumprod along dimensions
A = [1 2 3; 4 5 6];
a = cumsum(A)
b = cumsum(A, 2)
c = cumprod(A)
d = cumprod(A, 2)
f = cumsum([1 2 3 4])
g = cumsum([1; 2; 3])
h = cumprod([1 2 3 4])
k = cumsum([])
m = cumsum(zeros(0, 3))
n = cumsum(zeros(1, 0))
p = cumsum([1 NaN 2])
q = cumsum([true false true])
try, r = cumsum(A, 3), catch err, disp(err.message); end
try, s = cumsum(5), catch err, disp(err.message); end
try, t = cumsum(reshape(1:8, 2, 2, 2), 3), catch err, disp(err.message); end
try, u = cumsum([1 2 3], 1), catch err, disp(err.message); end
try, v = cumsum([0.1 0.2 0.3]), catch err, disp(err.message); end
try, w = cumprod([2 2 2 2], 2), catch err, disp(err.message); end
try, x = cumsum('ab'), catch err, disp(err.message); end
try, y = cumsum({1}), catch err, disp(err.message); end
try, z = cummax([1 3 2 5 4]), catch err, disp(err.message); end
try, cummin([5 3 4 1 2]), catch err, disp(err.message); end
try, [m1, i1] = cummax([1 3 2 5 4]), catch err, disp(err.message); end
try, cumsum(1:5)(end), catch err, disp(err.message); end
printf("done\n");
