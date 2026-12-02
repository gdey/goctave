% for loops over ranges
for k = 1:3
  printf("%d ", k);
end
printf("\n");
for k = 10:-4:0
  printf("%d ", k);
end
printf("\n");
for x = 0:0.25:1
  printf("%.2f ", x);
end
printf("\n");
count = 0;
for k = 1:0
  count++;
end
printf("%d\n", count);
for k = 1:3
end
printf("%d\n", k);
for k = 1:3
  k = k * 10;
  printf("%d ", k);
end
printf("\n");
s = 0;
for k = 1:100
  s = s + k;
end
printf("%d\n", s);
for k = 5
  printf("single %d\n", k);
end
n = 3;
for k = n:-1:1
  printf("%d", k);
end
printf("\n");
for k = []
  disp("never");
end
