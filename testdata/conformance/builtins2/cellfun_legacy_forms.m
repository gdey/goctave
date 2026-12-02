% cellfun with legacy string function names
c = {1, 'ab', [], {1, 2}, [1 2; 3 4], true, @sin};
try, a = cellfun('isempty', c), catch err, disp(err.message); end
try, b = cellfun('length', c), catch err, disp(err.message); end
try, d = cellfun('ndims', c), catch err, disp(err.message); end
try, f = cellfun('prodofsize', c), catch err, disp(err.message); end
try, g = cellfun('isreal', c), catch err, disp(err.message); end
try, h = cellfun('islogical', c), catch err, disp(err.message); end
try, k = cellfun('isclass', c, 'double'), catch err, disp(err.message); end
try, m = cellfun('size', c, 1), catch err, disp(err.message); end
try, n = cellfun('size', c, 2), catch err, disp(err.message); end
try, p = cellfun('numel', c), catch err, disp(err.message); end
try, q = cellfun('ischar', c), catch err, disp(err.message); end
try, r = cellfun('isnumeric', c), catch err, disp(err.message); end
try, s = cellfun('class', c, 'UniformOutput', false), catch err, disp(err.message); end
try, t = cellfun(@isempty, c), catch err, disp(err.message); end
try, u = cellfun(@numel, c), catch err, disp(err.message); end
try, v = cellfun(@class, c, 'UniformOutput', false), catch err, disp(err.message); end
try, w = cellfun('isempty', {}), catch err, disp(err.message); end
try, x = cellfun('length', cell(2, 2)), catch err, disp(err.message); end
try, y = cellfun('size', c), catch err, disp(err.message); end
try, z = cellfun('isclass', c), catch err, disp(err.message); end
try, class(cellfun('isempty', c)), catch err, disp(err.message); end
try, class(cellfun('length', c)), catch err, disp(err.message); end
try, cellfun('columns', {[1 2 3], 'ab'}), catch err, disp(err.message); end
try, cellfun('upper', {'a', 'b'}, 'UniformOutput', false), catch err, disp(err.message); end
try, cellfun('isnan', {1, NaN}), catch err, disp(err.message); end
try, cellfun("isempty", {[], 1}), catch err, disp(err.message); end
printf("done\n");
