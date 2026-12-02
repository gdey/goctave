% fieldnames, isfield, rmfield, numfields
s = struct('a', 1, 'b', 2, 'c', 3);
printf("%d %d\n", isfield(s, 'a'), isfield(s, 'z'));
disp(isfield(s, {'a', 'z', 'b'}));
printf("%d\n", isfield(5, 'a'));
s = rmfield(s, 'b');
f = fieldnames(s);
printf("%s ", f{:});
printf("\n");
printf("%d\n", numfields(s));
try
  s2 = rmfield(s, 'nope');
catch
  disp("caught");
end
printf("%d\n", numel(fieldnames(s)));
s.d = 4;
f = fieldnames(s);
printf("%s\n", f{end});
printf("%d\n", isrow(f));
t = rmfield(s, {'a', 'c'});
printf("%s %d\n", fieldnames(t){1}, numfields(t));
printf("%d\n", isfield(s, 'A'));
printf("%d\n", any(strcmp(fieldnames(s), 'c')));
