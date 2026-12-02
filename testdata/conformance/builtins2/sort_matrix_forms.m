% sort on matrices along dimensions
A = [3 1 2; 9 7 8; 4 6 5];
a = sort(A)
b = sort(A, 2)
c = sort(A, 1, 'descend')
d = sort(A, 2, 'descend')
[s, i] = sort(A)
[s, i] = sort(A, 2)
f = sort(A(:))'
try, g = sort(A, 3), catch err, disp(err.message); end
try, h = sort([1 NaN; NaN 0]), catch err, disp(err.message); end
try, k = sort([1 NaN; NaN 0], 2), catch err, disp(err.message); end
try, [s, i] = sort([2 2; 1 1; 2 1]), catch err, disp(err.message); end
try, m = sort(reshape([4 3 2 1 8 7 6 5], 2, 2, 2)), catch err, disp(err.message); end
try, n = sort(reshape([4 3 2 1 8 7 6 5], 2, 2, 2), 3), catch err, disp(err.message); end
try, p = sort(zeros(0, 3)), catch err, disp(err.message); end
try, q = sort(zeros(3, 0)), catch err, disp(err.message); end
try, r = sort(A, 0), catch err, disp(err.message); end
try, t = sort(A, 'descend', 2), catch err, disp(err.message); end
printf("done\n");
