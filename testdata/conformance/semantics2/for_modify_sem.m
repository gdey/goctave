% loop variable after the loop; modifying the loop variable or source inside
for k = 1:3
end
k
for k = 1:0
end
k
clear j2
for j2 = []
end
try, j2, catch err, disp(err.message); end
for k = 1:5
  if k == 3, break; end
end
k
for k = 1:3
  printf("%d ", k);
  k = k * 10;
  printf("%d ", k);
end
printf("\n");
k
v = [1 2 3];
for x = v
  v(end+1) = x * 10;
end
v
n = 3;
count = 0;
for k = 1:n
  n = 10;
  count++;
end
count, n
w = [1 2 3];
for k = 1:numel(w)
  w(k) = [];
  if numel(w) <= k, break; end
end
w
for k = [1 2 3]
  k += 1;
end
k
c = {1, 2};
for item = c
  item{1} = 99;
end
c, item
m = magic(3);
for col = m
  col(1) = 0;
end
m(1, :), col'
i = 0;
while i < 3
  i++;
end
i
printf("done\n");
