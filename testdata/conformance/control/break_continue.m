% break and continue in nested loops
for k = 1:10
  if k == 4
    break;
  end
  printf("%d ", k);
end
printf("\n");
for k = 1:6
  if mod(k, 2) == 0
    continue;
  end
  printf("%d ", k);
end
printf("\n");
for a = 1:3
  for b = 1:3
    if b == a
      continue;
    end
    if b > 2
      break;
    end
    printf("(%d,%d) ", a, b);
  end
end
printf("\n");
k = 0;
while true
  k++;
  if k < 3, continue; end
  if k > 5, break; end
  printf("%d ", k);
end
printf("\n");
found = 0;
for a = 1:5
  for b = 1:5
    if a * b == 12
      found = [a b];
      break;
    end
  end
  if any(found)
    break;
  end
end
printf("%d %d\n", found);
