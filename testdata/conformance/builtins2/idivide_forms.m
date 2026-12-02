% idivide with every rounding option and mixed operands
a = idivide(int32(7), int32(2))
b = idivide(int32(7), int32(2), 'fix')
c = idivide(int32(7), int32(2), 'floor')
d = idivide(int32(7), int32(2), 'ceil')
f = idivide(int32(7), int32(2), 'round')
g = idivide(int32(-7), int32(2))
h = idivide(int32(-7), int32(2), 'floor')
k = idivide(int32(-7), int32(2), 'ceil')
m = idivide(int32(-7), int32(2), 'round')
n = int32(7) / int32(2)
p = int32(-7) / int32(2)
q = idivide(int32([7 8 9]), int32(2))
try, r = idivide(int32(7), 2), catch err, disp(err.message); end
try, s = idivide(7, int32(2)), catch err, disp(err.message); end
try, t = idivide(7, 2), catch err, disp(err.message); end
try, u = idivide(int32(7), int32(0)), catch err, disp(err.message); end
try, v = idivide(int32(-7), int32(0)), catch err, disp(err.message); end
try, w = idivide(int32(0), int32(0)), catch err, disp(err.message); end
try, x = idivide(int8(7), int16(2)), catch err, disp(err.message); end
try, y = idivide(int32(7), int32(2), 'bogus'), catch err, disp(err.message); end
try, z = idivide(int32(10), int32([1 2 3 4])), catch err, disp(err.message); end
try, idivide(uint8(200), uint8(7), 'round'), catch err, disp(err.message); end
try, idivide(int8(-128), int8(-1)), catch err, disp(err.message); end
try, idivide(int32(7), 2.5), catch err, disp(err.message); end
try, class(idivide(int32(7), 2)), catch err, disp(err.message); end
try, idivide(int32(5), int32(2), 'round'), catch err, disp(err.message); end
try, idivide(int32(-5), int32(2), 'round'), catch err, disp(err.message); end
printf("done\n");
