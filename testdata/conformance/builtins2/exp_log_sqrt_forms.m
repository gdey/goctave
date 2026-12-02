% exp, log, sqrt of negatives, zeros and complex values
a = sqrt(-4)
b = sqrt([4 -9 0])
c = sqrt(0)
d = sqrt(-0)
f = log(0)
g = log(-1)
h = log([1 0 -1])
k = exp(0)
m = exp(1i * pi)
n = log(1)
p = log2(8)
q = log10(1000)
r = log10(0)
s = sqrt(2i)
t = exp(-Inf)
u = exp(Inf)
v = log(Inf)
w = sqrt(Inf)
x = sqrt(-Inf)
y = sqrt(NaN)
try, z = log(-0), catch err, disp(err.message); end
try, log2(0), catch err, disp(err.message); end
try, log2(-8), catch err, disp(err.message); end
try, log10(-100), catch err, disp(err.message); end
try, exp(710), catch err, disp(err.message); end
try, exp(-750), catch err, disp(err.message); end
try, [f2, e2] = log2(8), catch err, disp(err.message); end
try, [f2, e2] = log2(10), catch err, disp(err.message); end
try, log1p(0), catch err, disp(err.message); end
try, expm1(0), catch err, disp(err.message); end
try, sqrt(single(-4)), catch err, disp(err.message); end
try, sqrt(int8(16)), catch err, disp(err.message); end
try, sqrt('a'), catch err, disp(err.message); end
try, exp(true), catch err, disp(err.message); end
try, log([]), catch err, disp(err.message); end
try, sqrt(4) == 2, catch err, disp(err.message); end
try, realsqrt(-1), catch err, disp(err.message); end
try, reallog(-1), catch err, disp(err.message); end
try, cbrt(-8), catch err, disp(err.message); end
try, nthroot(-8, 3), catch err, disp(err.message); end
try, nthroot(16, 4), catch err, disp(err.message); end
try, nthroot(-16, 4), catch err, disp(err.message); end
try, exp(1) == e, catch err, disp(err.message); end
try, log(e), catch err, disp(err.message); end
try, sqrt(16 + 0i), catch err, disp(err.message); end
try, isreal(sqrt(16 + 0i)), catch err, disp(err.message); end
try, sqrt(complex(16, 0)), catch err, disp(err.message); end
printf("done\n");
