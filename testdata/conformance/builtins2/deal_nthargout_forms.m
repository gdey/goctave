% deal and nthargout
[a, b] = deal(1, 2)
[c, d] = deal(7)
f = deal(5)
try, [g, h] = deal(1, 2, 3), catch err, disp(err.message); end
try, [g, h, k] = deal(1, 2), catch err, disp(err.message); end
try, deal(), catch err, disp(err.message); end
try, m = nthargout(2, @max, [1 9 3]), catch err, disp(err.message); end
try, n = nthargout(1, @max, [1 9 3]), catch err, disp(err.message); end
try, p = nthargout([1 2], @max, [1 9 3]), catch err, disp(err.message); end
try, q = nthargout(2, @size, ones(2, 3)), catch err, disp(err.message); end
try, r = nthargout(3, @size, ones(2, 3)), catch err, disp(err.message); end
try, s = nthargout(2, 3, @size, ones(2, 3, 4)), catch err, disp(err.message); end
try, t = nthargout(0, @max, [1 2]), catch err, disp(err.message); end
try, u = nthargout(2, 'max', [1 9 3]), catch err, disp(err.message); end
try, v = nthargout(2, @sort, [3 1 2]), catch err, disp(err.message); end
try, w = nthargout(1.5, @max, [1 2]), catch err, disp(err.message); end
try, x = nthargout(2, @(v) v, 5), catch err, disp(err.message); end
try, y = nthargout(2, @ismember, 2, [5 2]), catch err, disp(err.message); end
try, z = nthargout(1:3, @size, ones(2, 3, 4)), catch err, disp(err.message); end
c2 = cell(1, 3);
[c2{:}] = deal('x')
[c2{1:2}] = deal(1, 2)
s2 = struct('f', {0, 0});
[s2.f] = deal(5, 6);
s2.f
try, [s2.f] = deal(9); [s2.f], catch err, disp(err.message); end
printf("done\n");
