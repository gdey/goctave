% reshape with [] placeholders, vectors of dims, and error cases
a = reshape(1:6, 2, 3)
b = reshape(1:6, 3, 2)
c = reshape(1:6, [], 2)
d = reshape(1:6, 3, [])
f = reshape(1:6, [2 3])
g = reshape(1:6, 6, 1)
h = reshape(1:8, 2, 2, 2)
k = reshape('abcdef', 2, 3)
m = reshape({1, 2, 3, 4}, 2, 2)
n = reshape(1:6, 1, [])
try, p = reshape(1:6, 4, []), catch err, disp(err.message); end
try, q = reshape(1:6, [], []), catch err, disp(err.message); end
try, r = reshape(1:6, 2, 2), catch err, disp(err.message); end
try, s = reshape([], 0, 3), catch err, disp(err.message); end
try, t = reshape(1:6, 2, 3, 1), catch err, disp(err.message); end
try, u = size(reshape(1:6, 2, 3, 1, 1)), catch err, disp(err.message); end
try, v = reshape(1:6, [2 3 1]), catch err, disp(err.message); end
try, w = size(reshape(1:6, 1, 2, 3)), catch err, disp(err.message); end
try, x = reshape(1:6, 2.5, []), catch err, disp(err.message); end
try, y = reshape(true(1, 4), 2, 2), catch err, disp(err.message); end
try, z = reshape(int8(1:4), 2, 2), catch err, disp(err.message); end
try, size(reshape(zeros(0, 3), 3, 0)), catch err, disp(err.message); end
printf("done\n");
