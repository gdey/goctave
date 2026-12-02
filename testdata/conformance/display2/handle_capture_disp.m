% anonymous functions with captured values
a = 2;
f1 = @(x) x + a
v = [1 2 3];
f2 = @(k) v(k)
s = 'txt';
f3 = @() s
c = {1, 2};
f4 = @() c
b = 1.5;
f5 = @(x) a * x + b
f1(1)
f2(2)
f3()
f5(2)
a = 100;
f1(1)
printf("done\n");
