% max and min: dims, two-arg forms, index outputs
A = [3 9 2; 8 1 7];
a = max(A)
b = min(A)
c = max(A, [], 2)
d = min(A, [], 2)
f = max(A, [], 1)
[m, i] = max(A)
[m, i] = min(A, [], 2)
g = max(A(:))
[m, i] = max(A(:))
h = max(A, 5)
k = min(A, 5)
n = max([1 5 3], [4 2 6])
p = max(3, [1 5])
q = max([])
r = max(zeros(0, 3))
s = max(zeros(3, 0))
[m, i] = max([])
t = max(5)
[m, i] = max([2 7 7 1])
[m, i] = min([2 1 1 7])
try, u = max(A, [], 3), catch err, disp(err.message); end
try, v = max([1 2; 3 4], [], 'all'), catch err, disp(err.message); end
try, w = max(A, [], [1 2]), catch err, disp(err.message); end
try, x = max([1 2 3], [1 2]), catch err, disp(err.message); end
try, y = max(A, 2), catch err, disp(err.message); end
try, z = max(1, 2, 3), catch err, disp(err.message); end
try, [m, i] = max(3, 5), catch err, disp(err.message); end
try, max('a', 'b'), catch err, disp(err.message); end
try, max('abc'), catch err, disp(err.message); end
try, max([true false]), catch err, disp(err.message); end
try, class(max([true false])), catch err, disp(err.message); end
try, max(int8([1 5 3])), catch err, disp(err.message); end
try, max(int8(5), 7.9), catch err, disp(err.message); end
try, class(max(int8(5), 7.9)), catch err, disp(err.message); end
try, max(single(1), 2), catch err, disp(err.message); end
try, class(max(single(1), 2)), catch err, disp(err.message); end
try, max({1, 2}), catch err, disp(err.message); end
printf("done\n");
