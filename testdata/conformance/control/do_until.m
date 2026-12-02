% do ... until executes the body at least once
k = 0;
do
  k++;
  printf("%d ", k);
until k >= 3
printf("\n");
n = 10;
do
  n++;
until true
printf("%d\n", n);
a = 48; b = 18;
do
  t = mod(a, b);
  a = b;
  b = t;
until b == 0
printf("gcd=%d\n", a);
count = 0;
do
  count += 2;
  if count == 6
    break;
  end
until count > 100
printf("%d\n", count);
