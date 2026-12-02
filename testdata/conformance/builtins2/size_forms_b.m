% size, columns, rows with every output arrangement
A = zeros(2, 3, 4);
s = size(A)
[r, c] = size(A)
[r, c, p] = size(A)
[r, c, p, q] = size(A)
size(A, 1)
size(A, 3)
size(A, 5)
try, size(A, [1 3]), catch err, disp(err.message); end
try, size(A, 1, 2), catch err, disp(err.message); end
try, [a, b] = size(A, [1 3]), catch err, disp(err.message); end
try, size(A, 0), catch err, disp(err.message); end
try, size(A, 1.5), catch err, disp(err.message); end
size([])
size(zeros(0, 3))
size('hello')
size({1, 2; 3, 4})
size(struct('a', {1, 2, 3}))
size(5)
size(@sin)
columns(A)
rows(A)
try, columns('abc'), catch err, disp(err.message); end
try, rows({}), catch err, disp(err.message); end
class(size(A))
try, size(int8([1 2 3])), catch err, disp(err.message); end
try, class(size(int8([1 2 3]))), catch err, disp(err.message); end
try, sz = size(1:0), catch err, disp(err.message); end
printf("done\n");
