% dynamic field names s.(name)
s = struct();
name = 'alpha';
s.(name) = 1;
s.('beta') = 2;
printf("%d %d\n", s.alpha, s.(name));
for k = 1:3
  s.(sprintf('f%d', k)) = k * 10;
end
printf("%d %d %d\n", s.f1, s.f2, s.f3);
f = fieldnames(s);
for k = 1:numel(f)
  printf("%s=%d ", f{k}, s.(f{k}));
end
printf("\n");
key = 'beta';
s.(key) += 5;
printf("%d\n", s.beta);
printf("%d\n", isfield(s, key));
t.('a').('b') = 3;
printf("%d\n", t.a.b);
total = 0;
for k = 1:numel(f)
  total += s.(f{k});
end
printf("%d\n", total);
g = ['f' num2str(2)];
printf("%d\n", s.(g));
