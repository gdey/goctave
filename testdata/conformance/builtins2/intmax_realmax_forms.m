% intmax, intmin, realmax, realmin, eps, flintmax with class args
a = intmax()
b = intmin()
c = intmax('int8')
d = intmin('int8')
f = intmax('uint8')
g = intmin('uint8')
h = intmax('int16')
k = intmax('uint16')
m = intmax('uint32')
n = intmin('int64')
p = realmax()
q = realmin()
r = eps()
s = flintmax()
try, t = realmax('single'), catch err, disp(err.message); end
try, u = realmin('single'), catch err, disp(err.message); end
try, v = eps('single'), catch err, disp(err.message); end
try, w = flintmax('single'), catch err, disp(err.message); end
try, x = eps(1), catch err, disp(err.message); end
try, y = eps(1000), catch err, disp(err.message); end
try, z = eps([1 100 1e10]), catch err, disp(err.message); end
try, eps(single(1)), catch err, disp(err.message); end
try, eps(0), catch err, disp(err.message); end
try, eps(Inf), catch err, disp(err.message); end
try, eps(NaN), catch err, disp(err.message); end
try, eps(-1), catch err, disp(err.message); end
try, intmax('double'), catch err, disp(err.message); end
try, intmax('single'), catch err, disp(err.message); end
try, intmax(int8(5)), catch err, disp(err.message); end
try, intmax(5), catch err, disp(err.message); end
try, intmin(uint16(1)), catch err, disp(err.message); end
try, intmax('bogus'), catch err, disp(err.message); end
try, class(intmax('uint8')), catch err, disp(err.message); end
try, class(realmax('single')), catch err, disp(err.message); end
try, class(eps('single')), catch err, disp(err.message); end
try, class(flintmax()), catch err, disp(err.message); end
try, realmax('double') == realmax, catch err, disp(err.message); end
try, realmax('int8'), catch err, disp(err.message); end
try, eps('int8'), catch err, disp(err.message); end
try, flintmax('double') == 2^53, catch err, disp(err.message); end
try, flintmax('int8'), catch err, disp(err.message); end
try, intmax + 1, catch err, disp(err.message); end
try, intmin - 1, catch err, disp(err.message); end
try, intmax('int8') + intmax('int8'), catch err, disp(err.message); end
try, realmax * 2, catch err, disp(err.message); end
try, realmin / 2 > 0, catch err, disp(err.message); end
try, realmin / 2^52, catch err, disp(err.message); end
try, realmin / 2^53, catch err, disp(err.message); end
printf("done\n");
