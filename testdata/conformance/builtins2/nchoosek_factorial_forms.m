% nchoosek, factorial, gamma at edge values
a = nchoosek(5, 2)
b = nchoosek(5, 0)
c = nchoosek(5, 5)
d = nchoosek(10, 3)
f = nchoosek([1 2 3], 2)
g = nchoosek(1:4, 3)
h = factorial(5)
k = factorial(0)
m = factorial([0 1 2 3 4])
n = factorial(20)
p = gamma(5)
q = gamma(0.5)^2
r = gamma([1 2 3 4])
try, s = gamma(0), catch err, disp(err.message); end
try, t = gamma(-1), catch err, disp(err.message); end
try, u = gamma(-0.5), catch err, disp(err.message); end
try, v = gamma(Inf), catch err, disp(err.message); end
try, w = gamma(-Inf), catch err, disp(err.message); end
try, x = gamma(NaN), catch err, disp(err.message); end
try, y = factorial(-1), catch err, disp(err.message); end
try, z = factorial(2.5), catch err, disp(err.message); end
try, nchoosek(3, 5), catch err, disp(err.message); end
try, nchoosek(-1, 2), catch err, disp(err.message); end
try, nchoosek(5, 2.5), catch err, disp(err.message); end
try, nchoosek([1 2 3], 0), catch err, disp(err.message); end
try, nchoosek([1 2 3], 4), catch err, disp(err.message); end
try, nchoosek('abc', 2), catch err, disp(err.message); end
try, nchoosek({1, 2, 3}, 2), catch err, disp(err.message); end
try, factorial(170) < Inf, catch err, disp(err.message); end
try, factorial(171), catch err, disp(err.message); end
try, gamma(171) < Inf, catch err, disp(err.message); end
try, gamma(172), catch err, disp(err.message); end
try, nchoosek(int8(5), 2), catch err, disp(err.message); end
try, factorial(int8(5)), catch err, disp(err.message); end
try, size(nchoosek(1:5, 2)), catch err, disp(err.message); end
printf("done\n");
