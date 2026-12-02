% empty structs and other corner cases
printf("%d\n", isempty(struct()));
e = struct('a', {});
printf("%d %d %d\n", isempty(e), numel(e), isstruct(e));
printf("%d\n", numel(fieldnames(e)));
e(1).a = 5;
printf("%d\n", numel(e));
s1 = struct('x', 1, 'y', [1 2]);
s2 = struct('x', 1, 'y', [1 2]);
printf("%d\n", isequal(s1, s2));
s2.y = [1 3];
printf("%d\n", isequal(s1, s2));
s = struct('m', magic(3), 'c', {{1, 'a'}}, 's', 'str');
printf("%d %d %s\n", s.m(2, 2), numel(s.c), s.s);
x.y = [];
printf("%d %d\n", isfield(x, 'y'), isempty(x.y));
try
  v = s.nofield;
catch
  disp("caught missing field");
end
z = struct('a', 1);
z(3).a = 3;
printf("%d %d\n", numel(z), isempty(z(2).a));
printf("%d\n", isrow(z));
q.a = 1;
q = rmfield(q, 'a');
printf("%d %d\n", numfields(q), numel(q));
