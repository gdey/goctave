% Inf, NaN and NA with each conversion
try, a = sprintf('%d', Inf), catch err, disp(err.message); end
try, b = sprintf('%d', -Inf), catch err, disp(err.message); end
try, c = sprintf('%d', NaN), catch err, disp(err.message); end
try, d = sprintf('%f', Inf), catch err, disp(err.message); end
try, f = sprintf('%f', NaN), catch err, disp(err.message); end
try, g = sprintf('%e', -Inf), catch err, disp(err.message); end
try, h = sprintf('%g', NaN), catch err, disp(err.message); end
try, k = sprintf('%x', Inf), catch err, disp(err.message); end
try, m = sprintf('%c', NaN), catch err, disp(err.message); end
try, n = sprintf('%s', Inf), catch err, disp(err.message); end
try, p = sprintf('%5d|', Inf), catch err, disp(err.message); end
try, q = sprintf('%-5d|', NaN), catch err, disp(err.message); end
try, r = sprintf('%05d|', Inf), catch err, disp(err.message); end
try, s = sprintf('%8.2f|', Inf), catch err, disp(err.message); end
try, t = sprintf('%+f', Inf), catch err, disp(err.message); end
try, u = sprintf('%+d', NaN), catch err, disp(err.message); end
try, v = sprintf('%d', NA), catch err, disp(err.message); end
try, w = sprintf('%f', NA), catch err, disp(err.message); end
try, x = sprintf('%g', NA), catch err, disp(err.message); end
try, y = sprintf('%i %u', Inf, Inf), catch err, disp(err.message); end
try, z = sprintf('%d %d %d', [1 Inf NaN]), catch err, disp(err.message); end
try, sprintf('%o', NaN), catch err, disp(err.message); end
try, sprintf('%E', Inf), catch err, disp(err.message); end
try, sprintf('%G', -Inf), catch err, disp(err.message); end
try, sprintf('%.0f', Inf), catch err, disp(err.message); end
try, sprintf('%5s|', NaN), catch err, disp(err.message); end
try, sprintf('%x', -Inf), catch err, disp(err.message); end
try, sprintf('%d', -NaN), catch err, disp(err.message); end
try, sprintf('%f', -NaN), catch err, disp(err.message); end
try, sprintf('%08.3f|', -Inf), catch err, disp(err.message); end
try, sprintf('% d', Inf), catch err, disp(err.message); end
try, sprintf('%3d|', -Inf), catch err, disp(err.message); end
try, sprintf('%d', single(Inf)), catch err, disp(err.message); end
try, sprintf('%d', single(NaN)), catch err, disp(err.message); end
printf("done\n");
