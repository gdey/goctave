% compound assignment and increment operators
x = 5;
x += 3;
printf("%d\n", x);
x -= 2;
printf("%d\n", x);
x *= 4;
printf("%d\n", x);
x /= 6;
printf("%d\n", x);
x ^= 2;
printf("%d\n", x);
x++;
printf("%d\n", x);
x--;
x--;
printf("%d\n", x);
++x;
printf("%d\n", x);
--x;
printf("%d\n", x);
v = [1 2 3];
v += 10;
disp(v);
v(2) += 5;
disp(v);
v *= 2;
disp(v);
s = 0;
for k = 1:4
  s += k;
end
printf("%d\n", s);
