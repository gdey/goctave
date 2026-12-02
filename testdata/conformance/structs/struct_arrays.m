% arrays of structs
s(1).a = 1;
s(2).a = 5;
printf("%d %d\n", size(s));
disp([s.a]);
s(3).a = 9;
printf("%d\n", numel(s));
p(2).name = 'second';
printf("%d %d\n", numel(p), isempty(p(1).name));
p(1).name = 'first';
n = {p.name};
printf("%s %s\n", n{:});
for k = 1:numel(s)
  printf("%d ", s(k).a * 2);
end
printf("\n");
s(2) = [];
disp([s.a]);
s(end + 1).a = 4;
printf("%d\n", numel(s));
q = repmat(struct('x', 0), 1, 3);
q(2).x = 7;
disp([q.x]);
s(1).b = 'new field';
printf("%d %d\n", isempty(s(2).b), isfield(s, 'b'));
printf("%d\n", sum([s.a]));
