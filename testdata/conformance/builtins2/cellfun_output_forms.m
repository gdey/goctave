% cellfun: UniformOutput, multiple outputs and inputs, empty cells
try, a = cellfun(@(x) x * 2, {1, 2, 3}), catch err, disp(err.message); end
try, b = cellfun(@(x) x * 2, {1, 2, 3}, 'UniformOutput', false), catch err, disp(err.message); end
try, c = cellfun(@(x, y) x + y, {1, 2}, {10, 20}), catch err, disp(err.message); end
try, [mx, ix] = cellfun(@max, {[1 5 3], [7 2]}), catch err, disp(err.message); end
try, [mx, ix] = cellfun(@max, {[1 5 3], [7 2]}, 'UniformOutput', false), catch err, disp(err.message); end
try, d = cellfun(@(x) x * 2, {1, 2; 3, 4}), catch err, disp(err.message); end
try, f = cellfun(@(x) x * 2, {1; 2}), catch err, disp(err.message); end
try, g = cellfun(@(x) x, {}), catch err, disp(err.message); end
try, h = cellfun(@(x) x, {}, 'UniformOutput', false), catch err, disp(err.message); end
try, k = cellfun(@(x) x, cell(0, 3)), catch err, disp(err.message); end
try, size(cellfun(@(x) x, cell(0, 3))), catch err, disp(err.message); end
try, m = cellfun(@numel, {'ab', 'cde'; 'f', ''}), catch err, disp(err.message); end
try, n = cellfun(@(x) x > 1, {1, 2, 3}), catch err, disp(err.message); end
try, class(cellfun(@(x) x > 1, {1, 2, 3})), catch err, disp(err.message); end
try, p = cellfun(@(x) char(97), {1, 2}), catch err, disp(err.message); end
try, class(cellfun(@(x) char(97), {1, 2})), catch err, disp(err.message); end
try, q = cellfun(@(x) int8(x), {1, 2}), catch err, disp(err.message); end
try, class(cellfun(@(x) int8(x), {1, 2})), catch err, disp(err.message); end
try, r = cellfun(@(x) single(x), {1, 2}), catch err, disp(err.message); end
try, s = cellfun(@upper, {'a', 'b'}, 'UniformOutput', false), catch err, disp(err.message); end
try, t = cellfun(@(x) [x '!'], {'a', 'b'}, 'uniformoutput', false), catch err, disp(err.message); end
try, u = cellfun(@(x) x, {1, 2}, 'UniformOutput', 0), catch err, disp(err.message); end
try, v = cellfun(@(x) x, {1, 2}, 'UniformOutput', true), catch err, disp(err.message); end
try, w = cellfun(@plus, {1, 2}, {3, 4}), catch err, disp(err.message); end
try, x = cellfun(@(varargin) numel(varargin), {1, 2}, {3, 4}, {5, 6}), catch err, disp(err.message); end
try, cellfun(@disp, {1, 'a'}), catch err, disp(err.message); end
try, y = cellfun(@(x) disp(x), {1, 2}), catch err, disp(err.message); end
try, cellfun(@(x) printf("%d\n", x), {1, 2}), catch err, disp(err.message); end
try, z = cellfun(@(s) s.a, {struct('a', 1), struct('a', 2)}), catch err, disp(err.message); end
try, cellfun(@isempty, {[], 'a', {}}), catch err, disp(err.message); end
try, cellfun(@(x) {x}, {1, 2}, 'UniformOutput', false), catch err, disp(err.message); end
try, cellfun(@(x) 1 + 2i, {1, 2}), catch err, disp(err.message); end
printf("done\n");
