% cat, horzcat, vertcat with mixed classes and empties
a = cat(1, [1 2], [3 4])
b = cat(2, [1 2], [3 4])
c = cat(3, [1 2], [3 4])
d = horzcat('ab', 'cd')
f = vertcat('ab', 'cd')
g = cat(1, {1}, {2})
h = cat(2, [], [1 2])
try, k = horzcat(), catch err, disp(err.message); end
m = vertcat([1 2])
try, n = cat(1), catch err, disp(err.message); end
try, p = cat(4, 1, 2), catch err, disp(err.message); end
try, size(cat(4, 1, 2)), catch err, disp(err.message); end
try, q = cat(2, int8(1), 2.7), catch err, disp(err.message); end
try, r = cat(2, 'a', 66), catch err, disp(err.message); end
try, s = cat(2, true, 2), catch err, disp(err.message); end
try, t = cat(2, single(1), 2), catch err, disp(err.message); end
try, class(cat(2, single(1), int8(2))), catch err, disp(err.message); end
try, u = cat(1, [1 2], []), catch err, disp(err.message); end
try, v = cat(1, zeros(1, 0), [1 2]), catch err, disp(err.message); end
try, w = cat(2, {1}, 2), catch err, disp(err.message); end
try, x = cat(2, {1}, {}), catch err, disp(err.message); end
try, y = [struct('a', 1), struct('a', 2)], catch err, disp(err.message); end
try, z = cat(3, {1}, {2}), catch err, disp(err.message); end
try, horzcat({1}, 'a', [2 3]), catch err, disp(err.message); end
printf("done\n");
