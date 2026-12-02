% dec2hex, hex2dec, dec2base, base2dec
try, a = dec2hex(255), catch err, disp(err.message); end
try, b = dec2hex(0), catch err, disp(err.message); end
try, c = dec2hex(255, 4), catch err, disp(err.message); end
try, d = dec2hex([10 255 4096]), catch err, disp(err.message); end
try, f = dec2hex(-1), catch err, disp(err.message); end
try, g = dec2hex(2^32), catch err, disp(err.message); end
try, h = hex2dec('FF'), catch err, disp(err.message); end
try, k = hex2dec('ff'), catch err, disp(err.message); end
try, m = hex2dec('0xFF'), catch err, disp(err.message); end
try, n = hex2dec({'A', '1F'}), catch err, disp(err.message); end
try, p = hex2dec('G'), catch err, disp(err.message); end
try, q = hex2dec(''), catch err, disp(err.message); end
try, r = hex2dec(['0A'; 'FF']), catch err, disp(err.message); end
try, s = dec2base(10, 3), catch err, disp(err.message); end
try, t = dec2base(255, 16), catch err, disp(err.message); end
try, u = dec2base(5, 2, 8), catch err, disp(err.message); end
try, v = dec2base(35, 36), catch err, disp(err.message); end
try, w = dec2base(10, 'ab'), catch err, disp(err.message); end
try, x = dec2base(10, 1), catch err, disp(err.message); end
try, y = dec2base(10, 37), catch err, disp(err.message); end
try, z = dec2base([1 2 3], 2), catch err, disp(err.message); end
try, base2dec('101', 2), catch err, disp(err.message); end
try, base2dec('zz', 36), catch err, disp(err.message); end
try, base2dec('ba', 'ab'), catch err, disp(err.message); end
try, base2dec('12', 2), catch err, disp(err.message); end
try, base2dec({'11', '101'}, 2), catch err, disp(err.message); end
try, dec2base(0, 2), catch err, disp(err.message); end
try, dec2base(-1, 2), catch err, disp(err.message); end
try, dec2base(1.5, 2), catch err, disp(err.message); end
try, dec2hex(1.5), catch err, disp(err.message); end
try, dec2hex(uint8(255)), catch err, disp(err.message); end
try, hex2dec('FFFFFFFFFFFFF'), catch err, disp(err.message); end
try, dec2hex(2^52), catch err, disp(err.message); end
try, hex2dec('1 F'), catch err, disp(err.message); end
try, dec2hex('a'), catch err, disp(err.message); end
printf("done\n");
