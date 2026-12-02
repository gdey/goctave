% struct() constructor forms
a = struct()
b = struct('x', 1)
c = struct('x', 1, 'y', 'two')
d = struct('x', {1, 2, 3});
size(d)
f = struct('x', {{1, 2, 3}})
g = struct('x', {})
h = struct('x', {1, 2}, 'y', 5);
size(h)
h(2)
k = struct('x', {{}})
m = struct('x', {1; 2});
size(m)
n = struct('x', [])
p = struct('x', {[]})
try, q = struct('x', {1, 2}, 'y', {3, 4, 5}), catch err, disp(err.message); end
try, r = struct('x'), catch err, disp(err.message); end
try, s = struct(1, 2), catch err, disp(err.message); end
try, t = struct('a b', 1), catch err, disp(err.message); end
try, u = struct('x', 1, 'x', 2), catch err, disp(err.message); end
try, v = struct(struct('a', 1)), catch err, disp(err.message); end
try, w = struct('x', cell(2, 2)); catch err, disp(err.message); end
try, size(w), catch err, disp(err.message); end
try, x = struct('x', {1, 2}, 'y', {{}}), catch err, disp(err.message); end
try, y = struct('x', {{1, 2}}, 'y', {3, 4}); catch err, disp(err.message); end
try, size(y), catch err, disp(err.message); end
try, y(1).x, catch err, disp(err.message); end
try, z = struct('x', {}, 'y', 5), catch err, disp(err.message); end
try, size(struct('x', cell(0, 3))), catch err, disp(err.message); end
try, struct('_a', 1), catch err, disp(err.message); end
try, struct('a1', 1, 'A1', 2), catch err, disp(err.message); end
try, struct({}), catch err, disp(err.message); end
try, struct('x', 1){1}, catch err, disp(err.message); end
try, isrow(struct('x', {1, 2, 3})), catch err, disp(err.message); end
printf("done\n");
