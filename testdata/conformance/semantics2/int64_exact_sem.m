% 64-bit integer exactness beyond 2^53
a = intmax('int64')
b = intmax('int64') - 1
c = int64(9007199254740993)
d = int64(9007199254740992) + int64(1)
f = uint64(18446744073709551615)
g = intmax('uint64') - 1
h = intmin('int64') + 1
k = int64(2)^53 + 1
m = int64(2)^62
n = int64(2)^63
p = int64(3)^39
q = int64(3)^40
r = intmax('int64') + 1
s = intmin('int64') - 1
t = intmax('int64') * 2
u = intmax('int64') / 2
v = intmax('int64') / int64(2)
w = int64(9007199254740993) * 1
x = int64(9007199254740993) + 0.5
y = int64(9007199254740993) * 1.5
z = int64(1e18) + int64(1)
try, a2 = int64(9223372036854775806) + 1, catch err, disp(err.message); end
try, b2 = int64(9223372036854775807), catch err, disp(err.message); end
try, c2 = uint64(9223372036854775808), catch err, disp(err.message); end
try, d2 = uint64(2)^64, catch err, disp(err.message); end
try, f2 = uint64(2)^63, catch err, disp(err.message); end
try, g2 = double(intmax('int64')), catch err, disp(err.message); end
try, h2 = double(intmax('int64')) == 2^63, catch err, disp(err.message); end
try, k2 = int64(2^63), catch err, disp(err.message); end
try, m2 = int64(-2^63), catch err, disp(err.message); end
try, n2 = intmax('int64') == 2^63, catch err, disp(err.message); end
try, p2 = intmax('int64') > 2^63 - 1024, catch err, disp(err.message); end
try, q2 = int64(5) * int64(3), catch err, disp(err.message); end
try, r2 = idivide(intmax('int64'), int64(10)), catch err, disp(err.message); end
try, s2 = mod(intmax('int64'), int64(10)), catch err, disp(err.message); end
try, t2 = mod(intmax('int64'), 10), catch err, disp(err.message); end
try, u2 = bitshift(int64(1), 62), catch err, disp(err.message); end
try, v2 = bitshift(uint64(1), 63), catch err, disp(err.message); end
try, w2 = intmax('uint64') - intmax('int64'), catch err, disp(err.message); end
try, x2 = sprintf('%d', intmax('int64')), catch err, disp(err.message); end
try, y2 = num2str(intmax('uint64')), catch err, disp(err.message); end
try, z2 = mat2str(intmax('int64')), catch err, disp(err.message); end
try, a3 = int64(123456789) * int64(1000000007), catch err, disp(err.message); end
try, b3 = int64(4611686018427387904) + int64(4611686018427387904), catch err, disp(err.message); end
try, c3 = -intmin('int64'), catch err, disp(err.message); end
try, d3 = abs(intmin('int64')), catch err, disp(err.message); end
try, f3 = int64(9007199254740993) == 9007199254740992, catch err, disp(err.message); end
try, g3 = int64(9007199254740993) > 9007199254740992, catch err, disp(err.message); end
try, h3 = sum(int64([9007199254740993 1])), catch err, disp(err.message); end
try, k3 = int64(10)^18, catch err, disp(err.message); end
try, m3 = int64(10)^19, catch err, disp(err.message); end
try, n3 = uint64(10)^19, catch err, disp(err.message); end
try, p3 = uint64(18446744073709551615) / uint64(3), catch err, disp(err.message); end
printf("done\n");
