% while loops
k = 0;
while k < 3
  k++;
  printf("k=%d\n", k);
end
n = 27;
steps = 0;
while n != 1
  if mod(n, 2) == 0
    n = n / 2;
  else
    n = 3 * n + 1;
  end
  steps++;
end
printf("steps=%d\n", steps);
while false
  disp("never");
end
total = 0;
j = 10;
while j > 0
  total += j;
  j -= 3;
end
printf("%d %d\n", total, j);
x = 1;
while x < 1000
  x *= 2;
end
printf("%d\n", x);
