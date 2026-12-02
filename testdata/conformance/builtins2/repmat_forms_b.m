% repmat on numbers, strings, cells, structs with odd counts
a = repmat([1 2], 2, 2)
b = repmat([1 2], 2)
c = repmat([1 2], [2 3])
d = repmat('ab', 1, 3)
f = repmat('ab', 2, 1)
g = repmat({1, 'x'}, 2, 1)
h = repmat(5, 0, 3)
k = repmat([1 2], 0)
m = repmat([1; 2], 1, 3)
try, n = repmat([1 2], 1, 2, 2), catch err, disp(err.message); end
try, p = repmat([1 2], -1, 2), catch err, disp(err.message); end
try, q = repmat(int8([1 2]), 2, 1), catch err, disp(err.message); end
try, r = repmat(true, 2, 2), catch err, disp(err.message); end
try, s = repmat([], 2, 2), catch err, disp(err.message); end
try, t = size(repmat(struct('a', 1), 2, 3)), catch err, disp(err.message); end
try, u = repmat('', 2, 2), catch err, disp(err.message); end
try, v = repmat([1 2], 1.5, 1), catch err, disp(err.message); end
try, w = repmat({}, 2, 2), catch err, disp(err.message); end
try, x = repmat(1:3, 2, 1), catch err, disp(err.message); end
try, y = repmat([1 2; 3 4], 1, 2), catch err, disp(err.message); end
printf("done\n");
