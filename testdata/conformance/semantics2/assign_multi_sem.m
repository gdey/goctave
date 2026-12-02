% multiple and chained assignment forms
a = b = 3
c = d = [1 2 3];
c, d
[p, q] = deal(1, 2)
[q, p] = deal(p, q)
[m, i] = max([4 9 2])
[~, i] = max([4 9 2])
[~, ~, v] = find([0 7 0 8])
x = (y = 4) + 1
y
try, eval('z = [w = 2, 3], w'), catch err, disp(err.message); end
[s.a, s.b] = deal(10, 20)
try, [t{1:2}] = deal('x', 'y'), catch err, disp(err.message); end
[u(1), u(2), u(3)] = deal(7, 8, 9)
[k1, k2] = size(ones(2, 5))
try, [a1, a1] = deal(1, 2), catch err, disp(err.message); end
try, [r1, r2] = deal(5); r1, r2, catch err, disp(err.message); end
try, e1 = e2 = e3 = 0, catch err, disp(err.message); end
try, eval('f1 = (f2 = 1):3'), catch err, disp(err.message); end
try, eval('[g1, g2] = (1:2)'), catch err, disp(err.message); end
try, eval('h = [1 2 3](2) = 5'), catch err, disp(err.message); end
n = 0;
n = n + (n = 5)
printf("done\n");
