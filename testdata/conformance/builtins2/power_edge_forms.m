% power edge cases
a = 0^0
b = (-8)^(1/3)
try, c = 2^[1 2 3], catch err, disp(err.message); end
d = [1 2; 3 4]^2
f = [1 2; 3 4]^-1
g = 2^0.5
h = (-1)^0.5
k = 2^-1
m = (-2)^2
n = -2^2
p = 2^3^2
q = [1 2 3].^2
r = 2.^[1 2 3]
s = [1 2 3].^[3 2 1]
t = 0^-1
u = Inf^0
v = NaN^0
w = 1^Inf
x = (-8)^(1/3) == 2
y = 0^0.5
try, z = [1 2 3]^2, catch err, disp(err.message); end
try, int8(2)^7, catch err, disp(err.message); end
try, int8(2)^8, catch err, disp(err.message); end
try, int8(-2)^7, catch err, disp(err.message); end
try, int8(2)^0.5, catch err, disp(err.message); end
try, class(int8(2)^2), catch err, disp(err.message); end
try, 2^int8(3), catch err, disp(err.message); end
try, class(2^int8(3)), catch err, disp(err.message); end
try, int8(2)^-1, catch err, disp(err.message); end
try, int8(10)^-1, catch err, disp(err.message); end
try, int8(2)^int8(2), catch err, disp(err.message); end
try, uint8(3).^[1 2 3 4 5 6], catch err, disp(err.message); end
try, (-1)^(1/3), catch err, disp(err.message); end
try, (-27)^(1/3), catch err, disp(err.message); end
try, nthroot(-27, 3), catch err, disp(err.message); end
try, [1 2; 3 4]^0, catch err, disp(err.message); end
try, [1 2; 3 4]^1, catch err, disp(err.message); end
try, [4 0; 0 9]^0.5, catch err, disp(err.message); end
try, 2^[1 2; 3 4] > 0, catch err, disp(err.message); end
try, true^2, catch err, disp(err.message); end
try, class(true^2), catch err, disp(err.message); end
try, 'a'^2, catch err, disp(err.message); end
try, single(2)^0.5, catch err, disp(err.message); end
try, class(single(2)^2), catch err, disp(err.message); end
try, (1i)^2, catch err, disp(err.message); end
try, 1i^2, catch err, disp(err.message); end
try, (-1)^2.0, catch err, disp(err.message); end
try, (-1)^[0.5 1 1.5 2], catch err, disp(err.message); end
try, [-1 4].^0.5, catch err, disp(err.message); end
try, 10^-2, catch err, disp(err.message); end
try, 10^308 * 10, catch err, disp(err.message); end
try, 2^1024, catch err, disp(err.message); end
try, 2^-1075, catch err, disp(err.message); end
try, 0^[1 0 -1], catch err, disp(err.message); end
try, power(2, 10), catch err, disp(err.message); end
try, mpower(2, 10), catch err, disp(err.message); end
printf("done\n");
