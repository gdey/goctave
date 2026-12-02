% logical, integer-class, single and complex arguments
try, a = sprintf('%d', true), catch err, disp(err.message); end
try, b = sprintf('%d %d', true, false), catch err, disp(err.message); end
try, c = sprintf('%f', true), catch err, disp(err.message); end
try, d = sprintf('%d', int8(-5)), catch err, disp(err.message); end
try, f = sprintf('%d', uint8(200)), catch err, disp(err.message); end
try, g = sprintf('%f', int8(5)), catch err, disp(err.message); end
try, h = sprintf('%x', uint8(255)), catch err, disp(err.message); end
try, k = sprintf('%d', int64(9007199254740993)), catch err, disp(err.message); end
try, m = sprintf('%d', intmax('uint64')), catch err, disp(err.message); end
try, n = sprintf('%.2f', single(pi)), catch err, disp(err.message); end
try, p = sprintf('%.10f', single(0.1)), catch err, disp(err.message); end
try, q = sprintf('%d', single(5)), catch err, disp(err.message); end
try, r = sprintf('%g', single(0.1)), catch err, disp(err.message); end
try, s = sprintf('%d', 3 + 4i), catch err, disp(err.message); end
try, t = sprintf('%f %f', 3 + 4i), catch err, disp(err.message); end
try, u = sprintf('%d ', [1+2i 3+4i]), catch err, disp(err.message); end
try, v = sprintf('%s', int8(65)), catch err, disp(err.message); end
try, w = sprintf('%c', uint8([72 105])), catch err, disp(err.message); end
try, x = sprintf('%d', int8([1 2 3])), catch err, disp(err.message); end
try, y = sprintf('%d ', int8([1 2 3])), catch err, disp(err.message); end
try, z = sprintf('%5.2f|', int16(7)), catch err, disp(err.message); end
try, sprintf('%d', 'a'), catch err, disp(err.message); end
try, sprintf('%d ', 'ab'), catch err, disp(err.message); end
try, sprintf('%d', {1}), catch err, disp(err.message); end
try, sprintf('%d', struct('a', 1)), catch err, disp(err.message); end
try, sprintf('%d', @sin), catch err, disp(err.message); end
try, sprintf('%s', @sin), catch err, disp(err.message); end
try, sprintf('%d %s', 5, "five"), catch err, disp(err.message); end
try, sprintf('%d', 1:3 > 2), catch err, disp(err.message); end
try, sprintf('%g ', [0.5 true]), catch err, disp(err.message); end
try, sprintf('%d', int8(5), 2.5), catch err, disp(err.message); end
try, sprintf('%i|', int32(-7), uint16(7)), catch err, disp(err.message); end
try, sprintf('%e', int8(5)), catch err, disp(err.message); end
try, sprintf('%g', uint64(18446744073709551615)), catch err, disp(err.message); end
try, sprintf(65), catch err, disp(err.message); end
try, sprintf([72 105]), catch err, disp(err.message); end
try, sprintf("%d", int64(-9223372036854775807) - 1), catch err, disp(err.message); end
printf("done\n");
