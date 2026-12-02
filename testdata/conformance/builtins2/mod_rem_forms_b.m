% mod and rem with negatives, zero, non-integers, int classes
a = mod(5, 3)
b = mod(-5, 3)
c = mod(5, -3)
d = mod(-5, -3)
f = rem(5, 3)
g = rem(-5, 3)
h = rem(5, -3)
k = rem(-5, -3)
m = mod(5, 0)
n = rem(5, 0)
p = mod(0, 5)
q = mod(5.5, 2)
r = mod(-5.5, 2)
s = rem(-5.5, 2)
t = mod(1:6, 3)
u = mod(10, [3 4 0])
v = mod([1 2; 3 4], 2)
w = mod(5, Inf)
x = mod(-5, Inf)
y = mod(Inf, 5)
z = mod(5, NaN)
try, mod(int8(5), int8(3)), catch err, disp(err.message); end
try, mod(int8(-5), int8(3)), catch err, disp(err.message); end
try, rem(int8(-5), int8(3)), catch err, disp(err.message); end
try, mod(int8(5), 3), catch err, disp(err.message); end
try, class(mod(int8(5), 3)), catch err, disp(err.message); end
try, mod(5, int8(3)), catch err, disp(err.message); end
try, mod(int8(5), int8(0)), catch err, disp(err.message); end
try, mod(uint8(5), uint8(7)), catch err, disp(err.message); end
try, mod(int8(-128), int8(-1)), catch err, disp(err.message); end
try, mod(0.3, 0.1), catch err, disp(err.message); end
try, rem(0.3, 0.1), catch err, disp(err.message); end
try, mod(1, 0.1), catch err, disp(err.message); end
try, mod(2^53, 3), catch err, disp(err.message); end
try, mod(-0, 5), catch err, disp(err.message); end
try, mod(5, 5), catch err, disp(err.message); end
try, mod(-1, 3), catch err, disp(err.message); end
try, mod('a', 2), catch err, disp(err.message); end
try, mod(true, 2), catch err, disp(err.message); end
try, mod(3 + 4i, 2), catch err, disp(err.message); end
try, mod([1 2 3], [1 2]), catch err, disp(err.message); end
try, mod(single(5.5), 2), catch err, disp(err.message); end
try, class(mod(single(5.5), 2)), catch err, disp(err.message); end
printf("done\n");
