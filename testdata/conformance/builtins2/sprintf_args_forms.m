% argument recycling, too few and too many arguments, no arguments
try, a = sprintf('%d ', [1 2 3]), catch err, disp(err.message); end
try, b = sprintf('%d,%d;', [1 2 3 4]), catch err, disp(err.message); end
try, c = sprintf('%d,%d;', [1 2 3]), catch err, disp(err.message); end
try, d = sprintf('%d,%d;', 1), catch err, disp(err.message); end
try, f = sprintf('%d %d'), catch err, disp(err.message); end
try, g = sprintf('hello'), catch err, disp(err.message); end
try, h = sprintf('%d'), catch err, disp(err.message); end
try, k = sprintf('%s'), catch err, disp(err.message); end
try, m = sprintf('%d\n', [1 2; 3 4]), catch err, disp(err.message); end
try, n = sprintf('%d %d\n', [1 2; 3 4]), catch err, disp(err.message); end
try, p = sprintf('%d ', 1, 2, 3), catch err, disp(err.message); end
try, q = sprintf('%d %s ', 1, 'a', 2, 'b'), catch err, disp(err.message); end
try, r = sprintf('%d-', [1 2], [3 4]), catch err, disp(err.message); end
try, s = sprintf('const ', 1, 2), catch err, disp(err.message); end
try, t = sprintf('%d', []), catch err, disp(err.message); end
try, u = sprintf('a%db', []), catch err, disp(err.message); end
try, v = sprintf('%d %d %d|', 1, 2), catch err, disp(err.message); end
try, w = sprintf('%d|%s|%d', 1), catch err, disp(err.message); end
try, x = sprintf('%s|%s|', 'ab'), catch err, disp(err.message); end
try, y = sprintf('%d: %s\n', 1, 'ab', 2, 'cd'), catch err, disp(err.message); end
try, z = sprintf('%d %f %s|', 1, 2.5, 'x', 3, 4.5, 'y'), catch err, disp(err.message); end
try, sprintf(''), catch err, disp(err.message); end
try, size(sprintf('')), catch err, disp(err.message); end
try, sprintf(), catch err, disp(err.message); end
try, sprintf('%d ', 1:0), catch err, disp(err.message); end
try, sprintf('%d ', zeros(0, 3)), catch err, disp(err.message); end
try, sprintf('%d %d ', 1, []), catch err, disp(err.message); end
try, sprintf('%d ', {1, 2}), catch err, disp(err.message); end
try, sprintf('%d ', (1:3)'), catch err, disp(err.message); end
try, sprintf('%d', 1, 2, 3), catch err, disp(err.message); end
try, sprintf('%d%d', 1, 2, 3), catch err, disp(err.message); end
try, sprintf('x', []), catch err, disp(err.message); end
try, sprintf('%%'), catch err, disp(err.message); end
try, sprintf('%% %d', 5), catch err, disp(err.message); end
try, sprintf('%5%|'), catch err, disp(err.message); end
try, sprintf('%'), catch err, disp(err.message); end
try, sprintf('abc%'), catch err, disp(err.message); end
try, sprintf('%z', 1), catch err, disp(err.message); end
try, sprintf('%d %q', 1, 2), catch err, disp(err.message); end
try, sprintf('%.2d', 5), catch err, disp(err.message); end
try, sprintf('%3$d', 1, 2, 3), catch err, disp(err.message); end
printf("done\n");
