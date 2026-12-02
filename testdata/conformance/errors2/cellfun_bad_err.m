% cellfun and arrayfun failure modes
try, cellfun(@(x) [x x], {1, 2}), catch err, disp(err.message); disp(err.identifier); end
try, cellfun(@(x) ['a' 'b'], {1, 2}), catch err, disp(err.message); end
try, cellfun(@(x) {x}, {1, 2}), catch err, disp(err.message); end
try, cellfun(@(x, y) x + y, {1, 2}, {1}), catch err, disp(err.message); end
try, cellfun(@(x) x, {1, 'a'}), catch err, disp(err.message); end
try, cellfun(@(x) x, {1, true}), catch err, disp(err.message); end
try, cellfun(@(x) x, {1, int8(2)}), catch err, disp(err.message); end
try, cellfun(@(x) [], {1, 2}), catch err, disp(err.message); end
try, cellfun(@numel, {1, 2}, 'BadOption', 1), catch err, disp(err.message); end
try, cellfun(5, {1}), catch err, disp(err.message); end
try, cellfun(@numel), catch err, disp(err.message); end
try, [a, b] = cellfun(@numel, {1, 2}), catch err, disp(err.message); end
try, arrayfun(@(x) [x x], 1:2), catch err, disp(err.message); disp(err.identifier); end
try, arrayfun(@(x, y) x + y, 1:2, 1:3), catch err, disp(err.message); end
try, arrayfun(@(x) ['a' 'b'], 1:2), catch err, disp(err.message); end
try, arrayfun(5, 1:2), catch err, disp(err.message); end
try, cellfun(@(x) error('my:id', 'boom %d', x), {7}), catch err, disp(err.message); disp(err.identifier); end
try, arrayfun(@(x) error('bang'), 1), catch err, disp(err.message); end
try, structfun(@(x) [x x], struct('a', 1, 'b', 2)), catch err, disp(err.message); end
try, cellfun(@(x) x(3), {[1 2]}), catch err, disp(err.message); end
try, cellfun('length', 5), catch err, disp(err.message); end
try, cellfun('isclass', {1}), catch err, disp(err.message); end
printf("done\n");
