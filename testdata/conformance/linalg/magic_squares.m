% magic squares
M = magic(3);
for r = 1:3
  printf("%d %d %d\n", M(r, :));
end
M4 = magic(4);
for r = 1:4
  printf("%2d %2d %2d %2d\n", M4(r, :));
end
printf("%d\n", all(sum(M4) == 34));
printf("%d\n", all(sum(M4, 2) == 34));
printf("%d %d\n", sum(diag(M4)), sum(diag(fliplr(M4))));
M5 = magic(5);
printf("%d %d\n", all(sum(M5) == 65), all(sum(M5, 2) == 65));
printf("%d\n", isequal(sort(M5(:))', 1:25));
printf("%d %d\n", trace(M), sum(diag(flipud(M))));
