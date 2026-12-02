% compact one-line control statements
x = 4;
if x > 3, disp("a"), end
if x > 5, disp("b"), else, disp("c"), end
if x > 3 disp("d"); end
for k = 1:3, printf("%d", k); end, printf("\n");
for k = 1:3 printf("%d", k * 2); end; printf("\n");
k = 0; while k < 3, k++; end, printf("%d\n", k);
while k > 0 k--; end
printf("%d\n", k);
switch x, case 4, disp("four"); otherwise, disp("other"); end
try, error("e1"); catch err, disp(err.message); end
try error("e2"); catch, disp("caught e2"); end
do k++; until k == 2
printf("%d\n", k);
if x == 4 y = 1; else y = 2; end, printf("%d\n", y);
