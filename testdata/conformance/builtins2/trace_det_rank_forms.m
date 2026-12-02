% trace, det, rank, inv on tiny exact matrices
a = trace([1 2; 3 4])
b = trace(5)
c = trace([])
d = det([1 2; 3 4])
f = det([2 0; 0 3])
g = det(eye(3))
h = det(5)
k = det([])
m = det([1 2; 2 4])
n = rank([1 2; 2 4])
p = rank([1 2; 3 4])
q = rank(zeros(3))
r = rank(5)
s = rank([])
t = inv([2 0; 0 4])
u = inv([1 2; 3 4])
v = inv(4)
w = inv(eye(2))
x = det(magic(3))
y = rank(magic(4))
try, z = trace([1 2 3]), catch err, disp(err.message); end
try, trace(ones(2, 3)), catch err, disp(err.message); end
try, det([1 2 3; 4 5 6]), catch err, disp(err.message); end
try, inv([1 2 3; 4 5 6]), catch err, disp(err.message); end
try, inv('a'), catch err, disp(err.message); end
try, inv({1}), catch err, disp(err.message); end
try, det(int8([1 2; 3 4])), catch err, disp(err.message); end
try, inv(int8([1 2; 3 4])), catch err, disp(err.message); end
try, det(single([1 2; 3 4])), catch err, disp(err.message); end
try, class(det(single([1 2; 3 4]))), catch err, disp(err.message); end
try, inv(0), catch err, disp(err.message); end
try, inv([]), catch err, disp(err.message); end
try, det(true(2)), catch err, disp(err.message); end
try, trace(magic(4)), catch err, disp(err.message); end
try, round(det([4 3; 6 3])), catch err, disp(err.message); end
try, [1 2; 3 4] * inv([1 2; 3 4]) == eye(2), catch err, disp(err.message); end
try, round(inv([4 7; 2 6]) * 10), catch err, disp(err.message); end
try, pinv([2 0; 0 4]), catch err, disp(err.message); end
try, det([1 2; 3 4]) == -2, catch err, disp(err.message); end
printf("done\n");
