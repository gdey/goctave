% diff with order and dimension
a = diff([1 4 9 16])
b = diff([1 4 9 16], 2)
c = diff([1 4 9 16], 3)
d = diff([1 4 9 16], 4)
f = diff([1; 4; 9])
A = [1 2 4; 8 16 32];
g = diff(A)
h = diff(A, 1, 2)
k = diff(A, 2, 2)
m = diff(A, 1, 1)
n = diff(5)
p = diff([])
q = diff([1 2])
try, r = diff(A, 2), catch err, disp(err.message); end
try, s = diff(A, 3), catch err, disp(err.message); end
try, t = diff([1 4 9], 0), catch err, disp(err.message); end
try, u = diff([1 4 9], -1), catch err, disp(err.message); end
try, v = diff([true false true]), catch err, disp(err.message); end
try, w = diff('ace'), catch err, disp(err.message); end
try, x = diff(int8([1 5 2])), catch err, disp(err.message); end
try, y = diff(uint8([5 1 7])), catch err, disp(err.message); end
try, z = diff({1, 2}), catch err, disp(err.message); end
try, size(diff(zeros(0, 3))), catch err, disp(err.message); end
try, size(diff(zeros(1, 0))), catch err, disp(err.message); end
try, diff(reshape(1:8, 2, 2, 2), 1, 3), catch err, disp(err.message); end
try, diff([1 NaN 3]), catch err, disp(err.message); end
try, diff(single([1 2.5])), catch err, disp(err.message); end
printf("done\n");
