% dec2bin and bin2dec
try, a = dec2bin(5), catch err, disp(err.message); end
try, b = dec2bin(0), catch err, disp(err.message); end
try, c = dec2bin(255), catch err, disp(err.message); end
try, d = dec2bin(5, 8), catch err, disp(err.message); end
try, f = dec2bin(5, 1), catch err, disp(err.message); end
try, g = dec2bin([1 2 3]), catch err, disp(err.message); end
try, h = dec2bin([1; 10; 100]), catch err, disp(err.message); end
try, k = dec2bin(2^40), catch err, disp(err.message); end
try, m = dec2bin(-3), catch err, disp(err.message); end
try, n = dec2bin(-1), catch err, disp(err.message); end
try, p = dec2bin(1.5), catch err, disp(err.message); end
try, q = dec2bin(uint8(200)), catch err, disp(err.message); end
try, r = dec2bin(int8(-5)), catch err, disp(err.message); end
try, s = dec2bin([]), catch err, disp(err.message); end
try, t = dec2bin(true), catch err, disp(err.message); end
try, u = dec2bin('a'), catch err, disp(err.message); end
try, v = dec2bin({1, 2}), catch err, disp(err.message); end
try, w = dec2bin(2^53), catch err, disp(err.message); end
try, x = dec2bin([1 2; 3 4]), catch err, disp(err.message); end
try, size(dec2bin([1 2; 3 4])), catch err, disp(err.message); end
try, y = bin2dec('101'), catch err, disp(err.message); end
try, z = bin2dec('0'), catch err, disp(err.message); end
try, bin2dec('11111111'), catch err, disp(err.message); end
try, bin2dec('1 0 1'), catch err, disp(err.message); end
try, bin2dec('102'), catch err, disp(err.message); end
try, bin2dec(''), catch err, disp(err.message); end
try, bin2dec(['101'; '111']), catch err, disp(err.message); end
try, bin2dec({'101', '11'}), catch err, disp(err.message); end
try, bin2dec('abc'), catch err, disp(err.message); end
try, bin2dec(5), catch err, disp(err.message); end
try, bin2dec(repmat('1', 1, 53)), catch err, disp(err.message); end
try, bin2dec('0b101'), catch err, disp(err.message); end
try, class(dec2bin(5)), catch err, disp(err.message); end
try, class(bin2dec('1')), catch err, disp(err.message); end
printf("done\n");
