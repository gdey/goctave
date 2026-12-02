% rot90, rotdim-free, kron
a = rot90([1 2; 3 4])
b = rot90([1 2; 3 4], 2)
c = rot90([1 2; 3 4], -1)
d = rot90([1 2 3])
f = rot90([1 2 3], 3)
g = rot90([1 2; 3 4], 4)
h = kron([1 2], [1 1])
k = kron([1 2; 3 4], eye(2))
m = kron(eye(2), [1 2; 3 4])
n = kron([1 2], [1; 2])
try, p = kron(2, [1 2 3]), catch err, disp(err.message); end
try, q = kron([1 2], []), catch err, disp(err.message); end
try, r = rot90('abc'), catch err, disp(err.message); end
try, s = rot90({1, 2}), catch err, disp(err.message); end
try, t = kron([1 2], [3 4], [5 6]), catch err, disp(err.message); end
try, u = rot90([1 2; 3 4], 1.5), catch err, disp(err.message); end
try, v = kron(int8([1 2]), int8([1 2])), catch err, disp(err.message); end
printf("done\n");
