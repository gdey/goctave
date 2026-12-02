% Integer types and bit manipulation.
a = uint8(200); b = uint8(100);
s = a + b;
d = b - a;
w = int16(a) * 3;
flags = bitor(bitshift(1, 3), 0x05);
masked = bitand(flags, 0b1010);
toggled = bitxor(flags, 255);
bits = bitget(uint8(170), 8:-1:1);
n = intmax('int32') + 1;
m = intmin('int8') - 1;
q = idivide(int32(7), int32(2));
r = mod(-7, 3) + rem(-7, 3);
h = dec2hex(255); v = hex2dec('FF'); bn = dec2bin(10, 8);
checksum = uint32(0);
bytes = uint8('checksum me');
for k = 1:numel(bytes)
  checksum = bitxor(bitshift(checksum, 1), uint32(bytes(k)));
  checksum = bitand(checksum, 0xFFFF);
end
tf = isa(a, 'integer') && isinteger(w) && ~isfloat(q);
c = class(a + 1.5);
big = uint64(18446744073709551615);
half = single(1) / 3;
