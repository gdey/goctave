% sum and prod on rows, columns, matrices, 3-d arrays with dims
A = [1 2 3; 4 5 6];
a = sum(A)
b = sum(A, 2)
c = sum(A, 1)
d = sum(A(:))
f = sum(A, 3)
g = sum([1 2 3])
h = sum([1; 2; 3])
k = prod(A)
m = prod(A, 2)
n = prod([])
p = sum([])
q = sum(zeros(0, 3))
r = sum(zeros(3, 0))
s = sum(zeros(0, 3), 2)
t = prod(zeros(0, 3))
B = reshape(1:8, 2, 2, 2);
u = sum(B)
v = sum(B, 3)
w = sum(sum(sum(B)))
try, x = sum(5, 1), catch err, disp(err.message); end
try, y = sum(5, 2), catch err, disp(err.message); end
try, z = sum([1 2 3], 1), catch err, disp(err.message); end
try, sum([1; 2; 3], 2), catch err, disp(err.message); end
try, sum(B(:)'), catch err, disp(err.message); end
try, prod(B, 3), catch err, disp(err.message); end
try, sum([1 NaN 3]), catch err, disp(err.message); end
try, sum([Inf -Inf]), catch err, disp(err.message); end
try, prod([1 2 3 4 5]), catch err, disp(err.message); end
try, sum(1:100), catch err, disp(err.message); end
try, sum([0.1 0.2 0.3]) == 0.6, catch err, disp(err.message); end
try, sum(zeros(1, 0)), catch err, disp(err.message); end
try, sum(zeros(0, 1)), catch err, disp(err.message); end
try, prod(zeros(1, 0)), catch err, disp(err.message); end
printf("done\n");
