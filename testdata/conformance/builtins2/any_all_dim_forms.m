% any/all on matrices, empties and with dimension arguments
A = [1 0 0; 0 0 0; 1 1 0];
a = any(A)
b = all(A)
c = any(A, 2)
d = all(A, 2)
f = any(A(:))
g = all(A(:))
h = any([])
k = all([])
m = any(zeros(0, 3))
n = all(zeros(0, 3))
p = any(zeros(3, 0))
q = all(zeros(3, 0))
r = any(zeros(0, 3), 2)
s = all(zeros(0, 3), 2)
t = any([0 0 0])
u = all([1 1 1])
v = any(NaN)
w = all([1 NaN])
try, x = any(A, 3), catch err, disp(err.message); end
try, y = all(A, 3), catch err, disp(err.message); end
try, z = any('a'), catch err, disp(err.message); end
try, any({1}), catch err, disp(err.message); end
try, all(struct('a', 1)), catch err, disp(err.message); end
try, any([0 0; 0 1], 1), catch err, disp(err.message); end
try, all(1:0), catch err, disp(err.message); end
try, any(true(2, 2, 2)), catch err, disp(err.message); end
try, all(ones(2, 2, 2), 3), catch err, disp(err.message); end
try, any(int8([0 0 1])), catch err, disp(err.message); end
try, any(1i), catch err, disp(err.message); end
try, all([]), catch err, disp(err.message); end
try, size(all(zeros(0, 0))), catch err, disp(err.message); end
try, any(A, 0), catch err, disp(err.message); end
printf("done\n");
