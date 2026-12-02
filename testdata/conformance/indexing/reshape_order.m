% reshape keeps column-major order
r = reshape(1:6, 2, 3);
disp(r);
disp(reshape(1:6, 3, 2));
printf("%d %d\n", size(reshape(1:6, [], 2)));
printf("%d %d\n", size(reshape(1:6, 3, [])));
printf("%d %d\n", size(reshape(1:6, [2 3])));
disp(reshape(r, 1, 6));
disp(reshape(r', 1, 6));
m = reshape(1:12, 3, 4);
printf("%d %d %d\n", m(2, 3), m(3, 4), m(1, 2));
printf("%d\n", numel(reshape(m, 2, 6)));
col = reshape(m, [], 1);
printf("%d %d\n", size(col));
try
  bad = reshape(1:6, 4, 2);
catch err
  disp("caught");
end
t = reshape('abcdef', 2, 3);
disp(t);
