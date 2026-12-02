% int2str rounding and shapes
a = int2str(5)
b = int2str(2.5)
c = int2str(3.5)
d = int2str(-2.5)
f = int2str(2.4999)
g = int2str([1.2 2.7 3.5])
h = int2str([1 2; 3 4])
k = int2str(1e10)
m = int2str(-0.4)
n = int2str(pi)
try, p = int2str(NaN), catch err, disp(err.message); end
try, q = int2str(Inf), catch err, disp(err.message); end
try, r = int2str([]), catch err, disp(err.message); end
try, s = int2str('a'), catch err, disp(err.message); end
try, t = int2str(true), catch err, disp(err.message); end
try, u = int2str(int8(5)), catch err, disp(err.message); end
try, v = int2str(3 + 4i), catch err, disp(err.message); end
try, w = int2str(1e20), catch err, disp(err.message); end
try, x = int2str({1}), catch err, disp(err.message); end
try, y = int2str([10; 200]), catch err, disp(err.message); end
try, z = int2str(123456789), catch err, disp(err.message); end
try, class(int2str(5)), catch err, disp(err.message); end
try, size(int2str([1 2; 3 4])), catch err, disp(err.message); end
try, int2str(0.5), catch err, disp(err.message); end
try, int2str(1.5), catch err, disp(err.message); end
try, int2str(-0.5), catch err, disp(err.message); end
try, int2str(-1.5), catch err, disp(err.message); end
printf("done\n");
