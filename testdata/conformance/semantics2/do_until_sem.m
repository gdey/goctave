% do-until loop semantics
k = 0;
do
  k++;
until k >= 3
k
k = 10;
do
  k++;
until true
k
k = 0;
try, eval('k = 0; do k++; until k > 2'); k, catch err, disp(err.message); end
n = 0;
do
  n++;
  if n == 2, break; end
until n > 5
n
v = [];
do
  v(end+1) = numel(v);
until numel(v) == 4
v
x = [1 1 0];
n = 0;
do
  n++;
  x(n) = 1;
until x
n, x
s = '';
do
  s = [s 'a'];
until strcmp(s, 'aaa')
s
i = 3;
do
  printf("%d ", i);
  i--;
until i == 0
printf("\n");
printf("done\n");
