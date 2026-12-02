% struct2cell and cell2struct
s = struct('a', 1, 'b', 'x');
c = struct2cell(s);
printf("%d %d\n", size(c));
printf("%d %s\n", c{1}, c{2});
t = cell2struct({1; 'x'}, {'a'; 'b'}, 1);
printf("%d %s\n", t.a, t.b);
u = cell2struct({5, 'y'}, {'n', 's'}, 2);
printf("%d %s\n", u.n, u.s);
printf("%d\n", isequal(s, t));
f = fieldnames(s);
vals = struct2cell(s);
for k = 1:numel(f)
  printf("%s -> %s\n", f{k}, num2str(vals{k}));
end
r = cell2struct(vals, f, 1);
printf("%d\n", isequal(r, s));
n = cell2struct({1 2; 3 4}, {'p', 'q'}, 2);
printf("%d %d %d\n", size(n), n(2).q);
