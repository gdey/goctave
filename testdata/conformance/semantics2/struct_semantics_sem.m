% struct semantics: emptiness, numel, field order, dynamic fields
r1 = isempty(struct())
r2 = isempty(struct('a', {}))
r3 = numel(struct('a', {{1, 2, 3}}))
r4 = numel(struct('a', {1, 2, 3}))
r5 = size(struct())
r6 = size(struct('a', {}))
s = struct();
s(3).x = 1
size(s)
s(1)
isempty(s(2).x)
t = struct('b', 1, 'a', 2);
t.c = 3;
fieldnames(t)'
t = rmfield(t, 'b');
t.b = 9;
fieldnames(t)'
t.('d') = 4;
key = 'e';
t.(key) = 5;
t.([key 'x']) = 6;
fieldnames(t)'
t.(key)
t.(sprintf('f%d', 1)) = 7;
t.f1
u = struct('a', {1, 2});
[u.a] = deal(0);
[u.a]
u(2).a = 'x';
class(u(2).a)
try, u(3) = struct('b', 1), catch err, disp(err.message); end
try, u(3) = struct('a', 5); size(u), catch err, disp(err.message); end
try, u(5).a = 1; size(u), catch err, disp(err.message); end
isfield(t, {'a', 'zz', 'e'})
isfield(t, 'a')
isrow(u)
v = struct('m', magic(3));
v.m(2, :)
v.m(2, 2) = 0;
v.m
w = struct('c', {{1, 'a'}});
w.c{2}
class(w.c)
x.a.b = 1;
x.a.c = 2;
x.a
y = x;
y.a.b = 100;
x.a.b
z = [struct('a', 1), struct('a', 2)];
size(z)
z(2)
try, z2 = [struct('a', 1), struct('b', 2)], catch err, disp(err.message); end
try, z3 = [struct('a', 1); struct('a', 2)]; size(z3), catch err, disp(err.message); end
try, isempty(struct('a', [])), catch err, disp(err.message); end
try, numel(struct('a', [])), catch err, disp(err.message); end
try, numel(struct('a', {{}})), catch err, disp(err.message); end
try, struct('a', {}) == struct('a', {}), catch err, disp(err.message); end
try, isequal(struct('a', 1, 'b', 2), struct('b', 2, 'a', 1)), catch err, disp(err.message); end
try, q = struct('a', 1); q(2).b = 2; q(1), catch err, disp(err.message); end
try, q = struct(); q.a(3).b = 1; size(q.a), catch err, disp(err.message); end
try, arrayfun(@(e) isempty(e.x), s), catch err, disp(err.message); end
try, p = struct('a', 1); p = setfield(p, 'b', 2); fieldnames(p)', catch err, disp(err.message); end
try, orderfields(struct('b', 1, 'a', 2)), catch err, disp(err.message); end
printf("done\n");
