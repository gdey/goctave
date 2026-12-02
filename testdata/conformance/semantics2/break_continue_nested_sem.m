% break and continue in nested loops of different kinds
for a = 1:3
  for b = 1:3
    if b == 2, continue; end
    if a == 2, break; end
    printf("(%d,%d) ", a, b);
  end
end
printf("\n");
n = 0;
while true
  n++;
  k = 0;
  do
    k++;
    if k == 2, continue; end
    if k > 3, break; end
    printf("[%d.%d] ", n, k);
  until false
  if n >= 2, break; end
end
printf("\n");
for a = 1:3
  switch a
    case 2
      continue;
    otherwise
      printf("a=%d ", a);
  end
end
printf("\n");
for a = 1:4
  try
    if a == 2, continue; end
    if a == 4, break; end
    printf("try %d ", a);
  catch
  end
end
printf("\n");
for a = 1:3
  unwind_protect
    if a == 2, continue; end
    printf("body %d ", a);
  unwind_protect_cleanup
    printf("cleanup %d ", a);
  end_unwind_protect
end
printf("\n");
found = [];
for a = 1:5
  for b = a:5
    if a * b == 12
      found = [a b];
      break;
    end
  end
  if !isempty(found), break; end
end
found
a, b
k = 0;
do
  k++;
  if mod(k, 2), continue; end
  printf("even %d ", k);
until k >= 6
printf("\n");
printf("done\n");
