% diag: build and extract with offsets
a = diag([1 2 3])
b = diag([1 2], 1)
c = diag([1 2], -1)
d = diag([1 2; 3 4])
f = diag([1 2 3; 4 5 6; 7 8 9], 1)
g = diag([1 2 3; 4 5 6; 7 8 9], -1)
h = diag([1 2 3; 4 5 6])
k = diag(5)
m = diag([1; 2])
n = diag([])
try, p = diag([1 2 3], 5)(1, :), catch err, disp(err.message); end
try, q = diag([1 2 3; 4 5 6; 7 8 9], 5), catch err, disp(err.message); end
try, r = diag([1 2], 2, 3), catch err, disp(err.message); end
try, s = diag(diag([1 2 3])), catch err, disp(err.message); end
try, t = double(diag('ab')), catch err, disp(err.message); end
try, u = diag({1, 2}), catch err, disp(err.message); end
try, v = diag([1 2 3], 1.5), catch err, disp(err.message); end
try, w = diag(int8([1 2])), catch err, disp(err.message); end
try, x = diag([true false]), catch err, disp(err.message); end
try, y = diag(ones(2, 2, 2)), catch err, disp(err.message); end
try, z = full(diag([1 2])) + 0, catch err, disp(err.message); end
printf("done\n");
