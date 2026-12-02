% abs, sign, real, imag, conj, angle, arg on complex and real values
z = 3 - 4i;
a = abs(z)
b = real(z)
c = imag(z)
d = conj(z)
f = angle(1i)
g = arg(-1)
h = sign(z)
k = sign([-2 0 3])
m = abs([-1 2; -3 4])
n = real([1+2i 3])
p = imag([1+2i 3])
q = conj([1+2i 3])
r = angle([1 1i -1 -1i]) / pi
s = isreal(conj(3))
t = imag(5)
try, u = real('a'), catch err, disp(err.message); end
try, v = abs('a'), catch err, disp(err.message); end
w = abs(true)
try, class(abs(true)), catch err, disp(err.message); end
try, abs(int8(-128)), catch err, disp(err.message); end
try, abs(int8([-5 5])), catch err, disp(err.message); end
try, sign(int8(-5)), catch err, disp(err.message); end
try, class(sign(int8(-5))), catch err, disp(err.message); end
try, sign(-0), catch err, disp(err.message); end
try, sign(NaN), catch err, disp(err.message); end
try, abs(-Inf), catch err, disp(err.message); end
try, abs(NaN), catch err, disp(err.message); end
try, angle(0), catch err, disp(err.message); end
try, angle(-0), catch err, disp(err.message); end
try, angle(-1 - 0i), catch err, disp(err.message); end
try, conj('a'), catch err, disp(err.message); end
try, real({1}), catch err, disp(err.message); end
try, isreal(complex(1, 0)), catch err, disp(err.message); end
try, isreal(real(complex(1, 0))), catch err, disp(err.message); end
try, iscomplex(1i * 1i), catch err, disp(err.message); end
try, abs(single(-2.5)), catch err, disp(err.message); end
try, class(imag(single(1 + 2i))), catch err, disp(err.message); end
try, sign(2i), catch err, disp(err.message); end
try, sign(-3 + 4i), catch err, disp(err.message); end
try, isreal(z * conj(z)), catch err, disp(err.message); end
try, z * conj(z), catch err, disp(err.message); end
try, abs(3 + 4i) == 5, catch err, disp(err.message); end
printf("done\n");
