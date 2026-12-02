% a for loop iterates over the columns of its expression
for c = [1 2; 3 4]
  printf("%d %d | ", c);
  printf("%d %d\n", size(c));
end
for v = [10 20 30]
  printf("%d ", v);
end
printf("\n");
n = 0;
for c = [1; 2; 3]
  n++;
  printf("%d elements\n", numel(c));
end
printf("%d\n", n);
for ch = 'abc'
  printf("[%s]", ch);
end
printf("\n");
M = magic(3);
for col = M
  printf("%d ", sum(col));
end
printf("\n");
for row = M'
  printf("%d ", row(1));
end
printf("\n");
