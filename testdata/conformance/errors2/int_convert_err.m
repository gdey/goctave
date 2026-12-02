% integer conversions saturate silently; invalid sources raise errors
a = int8(200)
b = uint8(-5)
c = int32('a')
d = int8(-200)
f = uint8(3.5)
g = uint8(2.5)
h = int8(-2.5)
k = int8(NaN)
m = int8(Inf)
n = int8(-Inf)
p = uint16(1e10)
q = int64(1e30)
r = int32([1.5 2.5 3.5 -1.5 -2.5])
try, int8({1}), catch err, disp(err.message); disp(err.identifier); end
try, int8(struct('a', 1)), catch err, disp(err.message); end
try, uint8(@sin), catch err, disp(err.message); end
try, int8(1 + 2i), catch err, disp(err.message); end
try, int8('abc'), catch err, disp(err.message); end
try, int8(true), catch err, disp(err.message); end
try, uint8(int16(-5)), catch err, disp(err.message); end
try, int8(uint8(200)), catch err, disp(err.message); end
try, double({1}), catch err, disp(err.message); end
try, double(struct()), catch err, disp(err.message); end
try, single({1}), catch err, disp(err.message); end
try, double(char({1})), catch err, disp(err.message); end
try, double(char(-1)), catch err, disp(err.message); end
try, char(struct()), catch err, disp(err.message); end
try, double(char(300)), catch err, disp(err.message); end
try, double(char(65.7)), catch err, disp(err.message); end
try, logical(int8(5)), catch err, disp(err.message); end
printf("done\n");
