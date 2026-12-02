% sort on vectors: directions, outputs, ties, NaN
a = sort([3 1 2])
b = sort([3 1 2], 'descend')
[s, i] = sort([3 1 2])
[s, i] = sort([3 1 2], 'descend')
[s, i] = sort([2 1 2 1])
[s, i] = sort([2 1 2 1], 'descend')
c = sort([3 NaN 1 NaN 2])
[s, i] = sort([3 NaN 1 NaN 2])
d = sort([3 NaN 1], 'descend')
[s, i] = sort([3 NaN 1], 'descend')
f = sort([3; 1; 2])
g = sort([])
h = sort(5)
k = sort([Inf -Inf 0 NaN])
m = sort([-0 0])
try, n = sort([3 1 2], 'ascend'), catch err, disp(err.message); end
try, p = sort([3 1 2], 'DESCEND'), catch err, disp(err.message); end
try, q = sort([3 1 2], 'up'), catch err, disp(err.message); end
try, r = sort([true false true]), catch err, disp(err.message); end
try, class(sort([true false true])), catch err, disp(err.message); end
try, s2 = sort(int8([3 -1 2])), catch err, disp(err.message); end
try, t = sort('hello'), catch err, disp(err.message); end
try, [u, v] = sort('hello'), catch err, disp(err.message); end
try, w = sort(single([2.5 1.5])), catch err, disp(err.message); end
try, x = sort(1:5, 'descend'), catch err, disp(err.message); end
try, y = sort([3 1 2], 2, 'descend'), catch err, disp(err.message); end
try, [z, zi] = sort(zeros(1, 0)), catch err, disp(err.message); end
printf("done\n");
