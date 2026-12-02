% deal distributes inputs to outputs
[a, b] = deal(1, 2);
printf("%d %d\n", a, b);
[a, b] = deal(b, a);
printf("%d %d\n", a, b);
[x, y, z] = deal(7);
printf("%d %d %d\n", x, y, z);
c = cell(1, 3);
[c{:}] = deal(0);
printf("%d ", c{:});
printf("\n");
[c{1:2}] = deal("p", "q");
printf("%s %s %d\n", c{:});
s = struct("v", {1, 2, 3});
[s.v] = deal(9);
printf("%d ", s.v);
printf("\n");
[p, q] = deal([1 2 3], "text");
printf("%d %s\n", numel(p), q);
