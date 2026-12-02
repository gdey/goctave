% unique on rows, columns and matrices with all outputs
a = unique([3 1 2 1 3])
[u, i, j] = unique([3 1 2 1 3])
b = unique([3; 1; 2; 1; 3])
[u, i, j] = unique([3; 1; 2; 1; 3])
c = unique([3 1; 2 1])
[u, i, j] = unique([3 1; 2 1])
d = unique([])
f = unique(5)
g = unique([1 NaN NaN 2])
try, [u, i, j] = unique([3 1 2 1 3], 'first'), catch err, disp(err.message); end
try, [u, i, j] = unique([3 1 2 1 3], 'last'), catch err, disp(err.message); end
try, h = unique([3 1 2 1 3], 'stable'), catch err, disp(err.message); end
try, [u, i, j] = unique([3 1 2 1 3], 'stable'), catch err, disp(err.message); end
try, k = unique([1 2; 1 2; 3 4], 'rows'), catch err, disp(err.message); end
try, [u, i, j] = unique([1 2; 3 4; 1 2], 'rows'), catch err, disp(err.message); end
try, m = unique(zeros(1, 0)), catch err, disp(err.message); end
try, n = unique(zeros(0, 1)), catch err, disp(err.message); end
try, p = unique(zeros(0, 3)), catch err, disp(err.message); end
try, q = unique('hello'), catch err, disp(err.message); end
try, r = unique([true false true]), catch err, disp(err.message); end
try, s = unique(int8([3 1 3])), catch err, disp(err.message); end
try, t = unique([1 1 1]), catch err, disp(err.message); end
try, size(unique(ones(2, 2))), catch err, disp(err.message); end
try, w = unique([-0 0]), catch err, disp(err.message); end
try, x = unique([Inf -Inf Inf]), catch err, disp(err.message); end
printf("done\n");
