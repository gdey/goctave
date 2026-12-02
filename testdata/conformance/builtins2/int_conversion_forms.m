% intN conversions of edge values: saturation and round-half-away
v = [NaN Inf -Inf 1e20 -1e20 2.5 3.5 -2.5 -3.5 0.5 -0.5 127.5 -128.5];
a = int8(v)
b = uint8(v)
c = int16(v)
d = int32(v)
f = int64(v)
g = uint64(v)
h = uint32(v)
k = uint16(v)
m = int8('a')
n = int8(true)
p = int8(single(2.5))
q = int8(int16(300))
r = uint8(int8(-5))
s = int16(uint8(200))
t = int32(uint32(4294967295))
u = uint32(int32(-1))
w = int8(127) + int8(1)
x = int8(-128) - int8(1)
y = uint8(0) - uint8(1)
z = -int8(-128)
try, int8(100) * 2, catch err, disp(err.message); end
try, int8(100) * 2.6, catch err, disp(err.message); end
try, int8(7) / 2, catch err, disp(err.message); end
try, int8(-7) / 2, catch err, disp(err.message); end
try, int8(5) / int8(2), catch err, disp(err.message); end
try, int8(1) / int8(0), catch err, disp(err.message); end
try, int8(-1) / int8(0), catch err, disp(err.message); end
try, int8(0) / int8(0), catch err, disp(err.message); end
try, uint8(1) / uint8(0), catch err, disp(err.message); end
try, int8(5) * 0.1, catch err, disp(err.message); end
try, int8(5) + 0.5, catch err, disp(err.message); end
try, int8(5) - 0.5, catch err, disp(err.message); end
try, uint8(5) - 10, catch err, disp(err.message); end
try, 10 - uint8(5), catch err, disp(err.message); end
try, -uint8(5), catch err, disp(err.message); end
try, abs(int8(-128)), catch err, disp(err.message); end
try, int8(-128) * -1, catch err, disp(err.message); end
try, int32(5) * 2.5, catch err, disp(err.message); end
try, int64(5) / int64(2), catch err, disp(err.message); end
try, bitshift(int8(64), 1), catch err, disp(err.message); end
try, double(int8(127)) + 1, catch err, disp(err.message); end
try, int8(3.5) == int8(4), catch err, disp(err.message); end
try, int8(2.5), catch err, disp(err.message); end
try, int8(-2.5), catch err, disp(err.message); end
try, int8(0.49999), catch err, disp(err.message); end
printf("done\n");
