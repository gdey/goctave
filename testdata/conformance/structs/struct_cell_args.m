% struct() with cell arguments builds struct arrays
s = struct('a', {1, 2, 3});
printf("%d %d\n", size(s));
printf("%d\n", s(2).a);
t = struct('c', {{1, 2}});
printf("%d %d %s\n", numel(t), numel(t.c), class(t.c));
e = struct('a', {});
printf("%d %d %d\n", size(e), isempty(e));
m = struct('a', {1, 2}, 'b', 'same');
printf("%d %s %s\n", numel(m), m(1).b, m(2).b);
printf("%d %d\n", m.a);
k = struct('x', {10; 20});
printf("%d %d\n", size(k));
z = struct('list', {{}});
printf("%d %d %d\n", numel(z), iscell(z.list), isempty(z.list));
w = struct('v', {[1 2 3]});
printf("%d %d\n", numel(w), numel(w.v));
q = struct('n', {'ab', 'cd'});
printf("%s %s\n", q.n);
