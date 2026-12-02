% escapes in single- versus double-quoted formats
try, a = double(sprintf('a\nb')), catch err, disp(err.message); end
try, b = double(sprintf("a\nb")), catch err, disp(err.message); end
try, c = double(sprintf('a\\nb')), catch err, disp(err.message); end
try, d = double(sprintf("a\\nb")), catch err, disp(err.message); end
try, f = double(sprintf('\t')), catch err, disp(err.message); end
try, g = double(sprintf('\\')), catch err, disp(err.message); end
try, h = double(sprintf('%s', 'a\nb')), catch err, disp(err.message); end
try, k = double(sprintf('%s', "a\nb")), catch err, disp(err.message); end
try, m = double(sprintf('\x41\101')), catch err, disp(err.message); end
try, n = double(sprintf('\a\b\f\r\v')), catch err, disp(err.message); end
try, p = double(sprintf('\0')), catch err, disp(err.message); end
try, q = double(sprintf('a\0b')), catch err, disp(err.message); end
try, r = double(sprintf('\q')), catch err, disp(err.message); end
try, s = double(sprintf('\')), catch err, disp(err.message); end
try, t = double(sprintf('%%')), catch err, disp(err.message); end
try, u = double(sprintf('\%')), catch err, disp(err.message); end
try, v = double(sprintf('\"')), catch err, disp(err.message); end
try, w = double(sprintf('\''')), catch err, disp(err.message); end
try, x = double(sprintf('\x4')), catch err, disp(err.message); end
try, y = double(sprintf('\1234')), catch err, disp(err.message); end
try, z = double(sprintf('\e')), catch err, disp(err.message); end
try, double('a\nb'), catch err, disp(err.message); end
try, double("a\nb"), catch err, disp(err.message); end
try, length('\n'), catch err, disp(err.message); end
try, length("\n"), catch err, disp(err.message); end
try, double("\\"), catch err, disp(err.message); end
try, double('\\'), catch err, disp(err.message); end
try, double(sprintf('\\\\')), catch err, disp(err.message); end
try, double(sprintf('%d\n', 5)), catch err, disp(err.message); end
try, double(sprintf('%c', '\n')), catch err, disp(err.message); end
try, double(sprintf('a\rb')), catch err, disp(err.message); end
try, double(sprintf('\x')), catch err, disp(err.message); end
try, double(sprintf('\xZZ')), catch err, disp(err.message); end
try, double(sprintf('\8')), catch err, disp(err.message); end
try, double(sprintf('\08')), catch err, disp(err.message); end
printf("done\n");
