% arrayfun forms
try, a = arrayfun(@(x) x^2, [1 2 3]), catch err, disp(err.message); end
try, b = arrayfun(@(x) x^2, [1 2; 3 4]), catch err, disp(err.message); end
try, c = arrayfun(@(x) x^2, [1; 2]), catch err, disp(err.message); end
try, d = arrayfun(@(x) {x}, [1 2]), catch err, disp(err.message); end
try, f = arrayfun(@(x) 1:x, [1 2 3], 'UniformOutput', false), catch err, disp(err.message); end
try, g = arrayfun(@(x, y) x + y, [1 2], [10 20]), catch err, disp(err.message); end
try, [p, q] = arrayfun(@(x) deal(x, -x), [1 2 3]), catch err, disp(err.message); end
try, h = arrayfun(@(x) x, []), catch err, disp(err.message); end
try, k = arrayfun(@(x) x, zeros(0, 3)), catch err, disp(err.message); end
try, size(arrayfun(@(x) x, zeros(0, 3))), catch err, disp(err.message); end
try, m = arrayfun(@(s) s.a * 2, struct('a', {1, 2, 3})), catch err, disp(err.message); end
try, n = arrayfun(@(c) upper(c), 'abc'), catch err, disp(err.message); end
try, class(arrayfun(@(c) upper(c), 'abc')), catch err, disp(err.message); end
try, p2 = arrayfun(@(x) x > 1, [1 2 3]), catch err, disp(err.message); end
try, q2 = arrayfun(@(c) numel(c), {1, 'ab'}), catch err, disp(err.message); end
try, r = arrayfun(@(c) class(c), {1, 'ab'}, 'UniformOutput', false), catch err, disp(err.message); end
try, s = arrayfun(@numel, {1, 'ab'}), catch err, disp(err.message); end
try, t = arrayfun(@(x) x, int8([1 2])), catch err, disp(err.message); end
try, class(arrayfun(@(x) x, int8([1 2]))), catch err, disp(err.message); end
try, u = arrayfun(@(x) x, true(1, 2)), catch err, disp(err.message); end
try, v = arrayfun(@(x) sprintf('%d', x), [1 2], 'UniformOutput', false), catch err, disp(err.message); end
try, w = arrayfun(@(k) k * 2, 1:3, 'ErrorHandler', @(e, varargin) 0), catch err, disp(err.message); end
try, x = arrayfun('sin', 0), catch err, disp(err.message); end
try, y = arrayfun(@(x) x, 5), catch err, disp(err.message); end
try, z = arrayfun(@(x) [], [1 2], 'UniformOutput', false), catch err, disp(err.message); end
try, arrayfun(@(x) printf("%d;", x), [1 2 3]); printf("\n"); catch err, disp(err.message); end
try, arrayfun(@(x, y) x * y, [1 2 3], 2), catch err, disp(err.message); end
printf("done\n");
