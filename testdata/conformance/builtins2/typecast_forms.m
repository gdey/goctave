% typecast reinterprets bytes (little-endian host assumed)
try, a = typecast(single(1), 'uint32'), catch err, disp(err.message); end
try, b = typecast(uint8([1 0 0 0]), 'uint32'), catch err, disp(err.message); end
try, c = typecast(uint8([0 0 128 63]), 'single'), catch err, disp(err.message); end
try, d = typecast(int8(-1), 'uint8'), catch err, disp(err.message); end
try, f = typecast(uint8(255), 'int8'), catch err, disp(err.message); end
try, g = typecast(uint16(258), 'uint8'), catch err, disp(err.message); end
try, h = typecast(1, 'uint64'), catch err, disp(err.message); end
try, k = typecast(uint32(1), 'uint8'), catch err, disp(err.message); end
try, m = typecast(uint8([1 2 3]), 'uint16'), catch err, disp(err.message); end
try, n = typecast(uint8([1 2 3 4]), 'uint16'), catch err, disp(err.message); end
try, p = typecast([1 2], 'uint8')(1:8), catch err, disp(err.message); end
try, q = typecast(5, 'bogus'), catch err, disp(err.message); end
try, r = typecast('a', 'uint8'), catch err, disp(err.message); end
try, s = typecast(true, 'uint8'), catch err, disp(err.message); end
try, t = typecast({1}, 'uint8'), catch err, disp(err.message); end
try, u = typecast(int16(-2), 'uint16'), catch err, disp(err.message); end
try, v = typecast(uint64(4607182418800017408), 'double'), catch err, disp(err.message); end
try, w = size(typecast(uint8(1:8)', 'uint16')), catch err, disp(err.message); end
try, x = size(typecast(uint8(1:8), 'uint16')), catch err, disp(err.message); end
try, y = class(typecast(single(1), 'int32')), catch err, disp(err.message); end
try, z = typecast(-0, 'uint64'), catch err, disp(err.message); end
try, typecast(uint8([]), 'uint16'), catch err, disp(err.message); end
try, typecast(single(NaN), 'uint32') > 0, catch err, disp(err.message); end
try, typecast(Inf, 'uint64'), catch err, disp(err.message); end
try, dec2hex(typecast(single(1), 'uint32')), catch err, disp(err.message); end
try, dec2hex(typecast(1, 'uint64')), catch err, disp(err.message); end
printf("done\n");
