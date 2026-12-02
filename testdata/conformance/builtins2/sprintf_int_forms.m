% sprintf integer conversions with flags, width and precision
try, a = sprintf('%d', 42), catch err, disp(err.message); end
try, b = sprintf('%5d|', 42), catch err, disp(err.message); end
try, c = sprintf('%-5d|', 42), catch err, disp(err.message); end
try, d = sprintf('%05d|', 42), catch err, disp(err.message); end
try, f = sprintf('%+d %+d', 42, -42), catch err, disp(err.message); end
try, g = sprintf('% d|% d', 42, -42), catch err, disp(err.message); end
try, h = sprintf('%.3d|', 7), catch err, disp(err.message); end
try, k = sprintf('%8.3d|', 7), catch err, disp(err.message); end
try, m = sprintf('%-8.3d|', 7), catch err, disp(err.message); end
try, n = sprintf('%i', 42), catch err, disp(err.message); end
try, p = sprintf('%u', 42), catch err, disp(err.message); end
try, q = sprintf('%x %X %o', 255, 255, 8), catch err, disp(err.message); end
try, r = sprintf('%#x %#o', 255, 8), catch err, disp(err.message); end
try, s = sprintf('%c%c%c', 72, 105, 33), catch err, disp(err.message); end
try, t = sprintf('%5c|%-5c|', 'a', 'b'), catch err, disp(err.message); end
try, u = sprintf('%d', -0), catch err, disp(err.message); end
try, v = sprintf('%d', 1.5), catch err, disp(err.message); end
try, w = sprintf('%d', 1e10), catch err, disp(err.message); end
try, x = sprintf('%d', 2^53), catch err, disp(err.message); end
try, y = sprintf('%d', 2^53 + 2), catch err, disp(err.message); end
try, z = sprintf('%d', 1e20), catch err, disp(err.message); end
try, sprintf('%d', -1.5), catch err, disp(err.message); end
try, sprintf('%i', 2.5), catch err, disp(err.message); end
try, sprintf('%x', 255.5), catch err, disp(err.message); end
try, sprintf('%x', -1), catch err, disp(err.message); end
try, sprintf('%u', -1), catch err, disp(err.message); end
try, sprintf('%o', 1.5), catch err, disp(err.message); end
try, double(sprintf('%c', 65.5)), catch err, disp(err.message); end
try, double(sprintf('%c', 300)), catch err, disp(err.message); end
try, sprintf('%5.1d|', 1.5), catch err, disp(err.message); end
try, sprintf('%d', 3.0), catch err, disp(err.message); end
try, sprintf('%d', 1e15), catch err, disp(err.message); end
try, sprintf('%d', 123456789012), catch err, disp(err.message); end
try, sprintf('%ld', 42), catch err, disp(err.message); end
try, sprintf('%hd', 42), catch err, disp(err.message); end
try, sprintf('%*d|', 5, 42), catch err, disp(err.message); end
try, sprintf('%-*d|', 5, 42), catch err, disp(err.message); end
try, sprintf('%.*f|', 2, pi), catch err, disp(err.message); end
try, sprintf('%*.*f|', 8, 2, pi), catch err, disp(err.message); end
try, sprintf('%d', intmax('int64')), catch err, disp(err.message); end
try, sprintf('%d', intmin('int64')), catch err, disp(err.message); end
try, sprintf('%u', intmax('uint64')), catch err, disp(err.message); end
try, sprintf('%x', intmax('uint64')), catch err, disp(err.message); end
try, sprintf('%d', uint8(200)), catch err, disp(err.message); end
try, sprintf('%+05d|', 42), catch err, disp(err.message); end
try, sprintf('%-05d|', 42), catch err, disp(err.message); end
try, sprintf('%0+5d|', 42), catch err, disp(err.message); end
try, sprintf('%d%%', 50), catch err, disp(err.message); end
printf("done\n");
