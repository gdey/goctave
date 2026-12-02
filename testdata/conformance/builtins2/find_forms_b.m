% find with n, direction, and multiple outputs
x = [0 3 0 5 7 0];
a = find(x)
b = find(x, 2)
c = find(x, 1, 'last')
d = find(x, 2, 'last')
[r, c2] = find(x)
[r, c2, v] = find(x)
A = [0 1; 2 0; 0 3];
f = find(A)
[r, c2] = find(A)
[r, c2, v] = find(A)
g = find([])
h = find(0)
k = find(zeros(1, 0))
m = find(zeros(0, 1))
n = find([0 0 0])
p = find([0; 0])
try, q = find(x > 100), catch err, disp(err.message); end
try, r = find(x', 2), catch err, disp(err.message); end
try, s = find('a b' == ' '), catch err, disp(err.message); end
try, t = find({1}), catch err, disp(err.message); end
try, u = find(x, 0), catch err, disp(err.message); end
try, v = find(x, -1), catch err, disp(err.message); end
try, w = find(x, 1, 'first'), catch err, disp(err.message); end
try, y = find(A, 2), catch err, disp(err.message); end
try, z = find(true), catch err, disp(err.message); end
try, [i1, j1] = find(zeros(2, 2)), catch err, disp(err.message); end
try, find(zeros(0, 3)), catch err, disp(err.message); end
printf("done\n");
