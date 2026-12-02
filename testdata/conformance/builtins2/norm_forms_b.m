% norm of vectors with several p and of small matrices
v = [3 4];
a = norm(v)
b = norm(v, 1)
c = norm(v, 2)
d = norm(v, Inf)
f = norm(v, -Inf)
g = norm(v, 'fro')
h = norm([3; 4])
A = [1 2; 3 4];
k = norm(A, 1)
m = norm(A, Inf)
n = norm(A, 'fro')^2
p = norm([])
q = norm(0)
r = norm(-5)
s = norm([1 1 1 1])
try, t = norm(v, 0), catch err, disp(err.message); end
try, u = norm(v, 3)^3, catch err, disp(err.message); end
try, w = norm(v, 'inf'), catch err, disp(err.message); end
try, x = norm(A, 'inf'), catch err, disp(err.message); end
try, y = norm(A, 3), catch err, disp(err.message); end
try, z = norm(v, 'bogus'), catch err, disp(err.message); end
try, norm([1 NaN]), catch err, disp(err.message); end
try, norm([1 Inf]), catch err, disp(err.message); end
try, norm(3 + 4i), catch err, disp(err.message); end
try, norm([1i 1])^2, catch err, disp(err.message); end
try, norm(int8([3 4])), catch err, disp(err.message); end
try, norm(single([3 4])), catch err, disp(err.message); end
try, class(norm(single([3 4]))), catch err, disp(err.message); end
try, norm('a'), catch err, disp(err.message); end
try, norm({1}), catch err, disp(err.message); end
try, norm(ones(2, 2, 2)), catch err, disp(err.message); end
try, round(norm(A) * 1e6) / 1e6, catch err, disp(err.message); end
try, norm(v, 0.5), catch err, disp(err.message); end
try, norm([3 4], 2) == 5, catch err, disp(err.message); end
try, norm(eye(3)), catch err, disp(err.message); end
try, norm(zeros(3)), catch err, disp(err.message); end
printf("done\n");
