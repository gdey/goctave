% bitand, bitor, bitxor, bitshift with doubles and int classes
a = bitand(12, 10)
b = bitor(12, 10)
c = bitxor(12, 10)
d = bitshift(1, 3)
f = bitshift(16, -2)
g = bitshift(1, [0 1 2 3])
h = bitand([12 13 14], 10)
k = bitand(uint8(255), uint8(15))
m = bitor(uint8(240), uint8(15))
n = bitxor(uint8(255), uint8(15))
p = bitshift(uint8(1), 7)
q = bitshift(uint8(1), 8)
r = bitshift(uint8(255), -4)
try, s = bitand(int8(-1), int8(15)), catch err, disp(err.message); end
try, t = bitshift(int8(1), 7), catch err, disp(err.message); end
try, u = bitshift(int8(-8), -1), catch err, disp(err.message); end
try, v = bitand(uint8(12), 10), catch err, disp(err.message); end
try, class(bitand(uint8(12), 10)), catch err, disp(err.message); end
try, w = bitand(12, uint8(10)), catch err, disp(err.message); end
try, x = bitor(uint16(1), uint8(2)), catch err, disp(err.message); end
try, y = bitand(true, true), catch err, disp(err.message); end
try, z = bitshift(1, 52), catch err, disp(err.message); end
try, bitshift(1, 53), catch err, disp(err.message); end
try, bitshift(1, 64), catch err, disp(err.message); end
try, bitshift(8, -4), catch err, disp(err.message); end
try, bitshift(8, -5), catch err, disp(err.message); end
try, bitshift(5, 2, 3), catch err, disp(err.message); end
try, bitshift(uint8(5), 2, 3), catch err, disp(err.message); end
try, bitand(2^52 + 1, 1), catch err, disp(err.message); end
try, bitxor(0, 0), catch err, disp(err.message); end
try, bitor([1 2; 4 8], 1), catch err, disp(err.message); end
try, bitand([1 2 3], [1 2 3]), catch err, disp(err.message); end
try, dec2bin(bitxor(5, 3)), catch err, disp(err.message); end
try, bitcmp(uint8(0)), catch err, disp(err.message); end
try, bitcmp(uint8(170)), catch err, disp(err.message); end
try, bitget(5, 1:3), catch err, disp(err.message); end
try, bitset(0, 3), catch err, disp(err.message); end
try, bitset(uint8(255), 1, 0), catch err, disp(err.message); end
try, flintmax == bitshift(1, 53), catch err, disp(err.message); end
printf("done\n");
