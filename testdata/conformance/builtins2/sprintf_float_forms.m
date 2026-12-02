% sprintf floating conversions
try, a = sprintf('%f', pi), catch err, disp(err.message); end
try, b = sprintf('%.2f', pi), catch err, disp(err.message); end
try, c = sprintf('%10.3f|', pi), catch err, disp(err.message); end
try, d = sprintf('%-10.3f|', pi), catch err, disp(err.message); end
try, f = sprintf('%010.3f|', -pi), catch err, disp(err.message); end
try, g = sprintf('%+.2f', pi), catch err, disp(err.message); end
try, h = sprintf('%e', pi), catch err, disp(err.message); end
try, k = sprintf('%.2e', 12345.678), catch err, disp(err.message); end
try, m = sprintf('%E', 0.000123), catch err, disp(err.message); end
try, n = sprintf('%g', pi), catch err, disp(err.message); end
try, p = sprintf('%g', 1e10), catch err, disp(err.message); end
try, q = sprintf('%g', 1e-5), catch err, disp(err.message); end
try, r = sprintf('%g', 100000), catch err, disp(err.message); end
try, s = sprintf('%g', 1000000), catch err, disp(err.message); end
try, t = sprintf('%g', 0.0001), catch err, disp(err.message); end
try, u = sprintf('%g', 0.00001), catch err, disp(err.message); end
try, v = sprintf('%G', 1e-10), catch err, disp(err.message); end
try, w = sprintf('%.3g', 1234.5678), catch err, disp(err.message); end
try, x = sprintf('%.10g', pi), catch err, disp(err.message); end
try, y = sprintf('%#g', 1), catch err, disp(err.message); end
try, z = sprintf('%#.3g', 1), catch err, disp(err.message); end
try, sprintf('%.0f', 0.5), catch err, disp(err.message); end
try, sprintf('%.0f', 1.5), catch err, disp(err.message); end
try, sprintf('%.0f', 2.5), catch err, disp(err.message); end
try, sprintf('%.0f', -0.5), catch err, disp(err.message); end
try, sprintf('%f', -0), catch err, disp(err.message); end
try, sprintf('%g', -0), catch err, disp(err.message); end
try, sprintf('%.1f', 0.05), catch err, disp(err.message); end
try, sprintf('%.1f', 0.15), catch err, disp(err.message); end
try, sprintf('%.1f', 0.25), catch err, disp(err.message); end
try, sprintf('%.2f', 1.005), catch err, disp(err.message); end
try, sprintf('%5.0f|', 42), catch err, disp(err.message); end
try, sprintf('%.15g', 0.1), catch err, disp(err.message); end
try, sprintf('%.17g', 0.1), catch err, disp(err.message); end
try, sprintf('%.20f', 0.1), catch err, disp(err.message); end
try, sprintf('%g', 123456789), catch err, disp(err.message); end
try, sprintf('%g', 0.1 + 0.2), catch err, disp(err.message); end
try, sprintf('%f', 1e20), catch err, disp(err.message); end
try, sprintf('%e', 0), catch err, disp(err.message); end
try, sprintf('%g', 0), catch err, disp(err.message); end
try, sprintf('%a', 1), catch err, disp(err.message); end
try, sprintf('%.3e', 1e100), catch err, disp(err.message); end
try, sprintf('%.3e', 1e-100), catch err, disp(err.message); end
try, sprintf('%f', 5), catch err, disp(err.message); end
try, sprintf('%g', 5), catch err, disp(err.message); end
try, sprintf('% f', pi), catch err, disp(err.message); end
try, sprintf('%#.0f', 3), catch err, disp(err.message); end
try, sprintf('%g', 1e15), catch err, disp(err.message); end
try, sprintf('%g', 1e16), catch err, disp(err.message); end
try, sprintf('%g', 99999.5), catch err, disp(err.message); end
try, sprintf('%g', 999999.5), catch err, disp(err.message); end
printf("done\n");
