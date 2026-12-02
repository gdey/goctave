% struct2cell, cell2struct shapes
s = struct('a', 1, 'b', 'two', 'c', [3 4]);
a = struct2cell(s)
t = struct('a', {1, 2}, 'b', {'x', 'y'});
b = struct2cell(t)
size(b)
c = cell2struct({1; 'two'}, {'a'; 'b'}, 1)
d = cell2struct({1, 'two'}, {'a', 'b'}, 2)
try, f = cell2struct({1, 2; 3, 4}, {'a', 'b'}, 2), catch err, disp(err.message); end
try, size(f), catch err, disp(err.message); end
try, g = cell2struct({1, 2; 3, 4}, {'a', 'b'}, 1), catch err, disp(err.message); end
try, size(g), catch err, disp(err.message); end
try, h = cell2struct({1; 2}, {'a', 'b'}), catch err, disp(err.message); end
try, k = cell2struct({1, 2}, {'a', 'b'}), catch err, disp(err.message); end
try, m = cell2struct({}, {}, 1), catch err, disp(err.message); end
try, n = cell2struct({1, 2}, 'ab', 2), catch err, disp(err.message); end
try, p = cell2struct({1; 2}, ['a'; 'b'], 1), catch err, disp(err.message); end
try, q = cell2struct({1, 2}, {'a'}, 2), catch err, disp(err.message); end
try, r = cell2struct({1, 2}, {'a', 'a'}, 2), catch err, disp(err.message); end
try, u = cell2struct({1, 2}, {'a', '1b'}, 2), catch err, disp(err.message); end
try, v = struct2cell(struct()), catch err, disp(err.message); end
try, size(struct2cell(struct())), catch err, disp(err.message); end
try, size(struct2cell(struct('a', {}))), catch err, disp(err.message); end
try, w = struct2cell(5), catch err, disp(err.message); end
try, x = cell2struct(struct2cell(s), fieldnames(s), 1), catch err, disp(err.message); end
try, isequal(x, s), catch err, disp(err.message); end
try, y = [fieldnames(s), struct2cell(s)], catch err, disp(err.message); end
try, z = cell2struct(cell(2, 0), {'a', 'b'}, 1), catch err, disp(err.message); end
try, size(z), catch err, disp(err.message); end
printf("done\n");
