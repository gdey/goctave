% growing cell arrays
c = {};
c{end + 1} = 'a';
c{end + 1} = 2;
c(end + 1) = {[3 3]};
printf("%d\n", numel(c));
c = [c, {'x'}];
printf("%d\n", numel(c));
c = [c, {5, 6}];
printf("%d\n", numel(c));
c = [{'first'}, c];
printf("%d %s\n", numel(c), c{1});
d = [c(1:2), c(end)];
printf("%d %d\n", numel(d), d{3});
printf("%d %d\n", size(c));
v = {};
for k = 1:4
  v{k} = k^2;
end
printf("%d ", v{:});
printf("\n");
w = [v; v];
printf("%d %d\n", size(w));
w2 = [v, v];
printf("%d %d\n", size(w2));
col = {};
col{end + 1, 1} = 'r1';
col{end + 1, 1} = 'r2';
printf("%d %d\n", size(col));
e = [{}, {1}];
printf("%d\n", numel(e));
e = [e, {}];
printf("%d\n", numel(e));
