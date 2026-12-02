% triu and tril on square and non-square matrices with offsets
A = magic(4);
a = triu(A)
b = tril(A)
c = triu(A, 1)
d = tril(A, -1)
f = triu(A, -1)
g = tril(A, 1)
B = reshape(1:6, 2, 3);
h = triu(B)
k = tril(B)
m = triu(B')
n = tril(B', -1)
try, p = triu(A, 10), catch err, disp(err.message); end
try, q = tril(A, -10), catch err, disp(err.message); end
try, r = triu([1 2 3]), catch err, disp(err.message); end
try, s = tril([1; 2; 3]), catch err, disp(err.message); end
try, t = triu(5), catch err, disp(err.message); end
try, u = triu([]), catch err, disp(err.message); end
try, v = tril(int8(magic(3))), catch err, disp(err.message); end
try, w = triu(true(3)), catch err, disp(err.message); end
try, x = triu(ones(2, 2, 2)), catch err, disp(err.message); end
try, y = tril({1, 2; 3, 4}), catch err, disp(err.message); end
printf("done\n");
