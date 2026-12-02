% sprintf with %s and mixed string/number arguments
try, a = sprintf('%s', 'abc'), catch err, disp(err.message); end
try, b = sprintf('%5s|%-5s|', 'ab', 'cd'), catch err, disp(err.message); end
try, c = sprintf('%.3s|', 'abcdef'), catch err, disp(err.message); end
try, d = sprintf('%8.3s|', 'abcdef'), catch err, disp(err.message); end
try, f = sprintf('%s', 65), catch err, disp(err.message); end
try, g = sprintf('%s', 3.5), catch err, disp(err.message); end
try, h = sprintf('%s', [72 105]), catch err, disp(err.message); end
try, k = sprintf('%d', 'abc'), catch err, disp(err.message); end
try, m = sprintf('%s-%s', 'ab', 'cd'), catch err, disp(err.message); end
try, n = sprintf('%s', 'ab', 'cd'), catch err, disp(err.message); end
try, p = sprintf('%s=%d', 'x', 5), catch err, disp(err.message); end
try, q = sprintf('%s=%d ', 'x', 5, 'y', 6), catch err, disp(err.message); end
try, r = sprintf('%d %s', 5, 'abc'), catch err, disp(err.message); end
try, s = sprintf('%s %d', 'abc', 5), catch err, disp(err.message); end
try, t = sprintf('%s', ''), catch err, disp(err.message); end
try, u = sprintf('[%s]', ''), catch err, disp(err.message); end
try, v = sprintf('%s', "dq\n"), catch err, disp(err.message); end
try, w = sprintf('%c', 'hello'), catch err, disp(err.message); end
try, x = sprintf('%c|', 'abc'), catch err, disp(err.message); end
try, y = sprintf('%5s|', 'toolongstring'), catch err, disp(err.message); end
try, z = sprintf('%s', ['ab'; 'cd']), catch err, disp(err.message); end
try, sprintf('%s', 1e10), catch err, disp(err.message); end
try, sprintf('%s', -1), catch err, disp(err.message); end
try, sprintf('%s', pi), catch err, disp(err.message); end
try, double(sprintf('%s', 1000)), catch err, disp(err.message); end
try, sprintf('%d', '1'), catch err, disp(err.message); end
try, sprintf('%f', 'a'), catch err, disp(err.message); end
try, double(sprintf('%s|', 'ab', 5, 'cd')), catch err, disp(err.message); end
try, sprintf('%s and %s', 'one'), catch err, disp(err.message); end
try, sprintf('%d, %s', 1, 'two', 3, 'four'), catch err, disp(err.message); end
try, double(sprintf('%s', true)), catch err, disp(err.message); end
try, sprintf('%s', {}), catch err, disp(err.message); end
try, sprintf('%s', {'a'}), catch err, disp(err.message); end
try, sprintf('%s', []), catch err, disp(err.message); end
try, sprintf('%d', []), catch err, disp(err.message); end
try, sprintf('[%d]', []), catch err, disp(err.message); end
try, sprintf('[%s]', []), catch err, disp(err.message); end
try, sprintf('[%d %d]', []), catch err, disp(err.message); end
try, sprintf('%s', 'a', [], 'b'), catch err, disp(err.message); end
try, sprintf('%c%c', 'a', 66, 'c'), catch err, disp(err.message); end
try, double(sprintf('%s', 0)), catch err, disp(err.message); end
try, double(sprintf('%c', 0)), catch err, disp(err.message); end
try, sprintf('%x', 'a'), catch err, disp(err.message); end
try, sprintf('%5.2s|', 'abc'), catch err, disp(err.message); end
try, sprintf('%s', 'a':'e'), catch err, disp(err.message); end
printf("done\n");
