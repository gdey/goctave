% floating-point range semantics
n1 = numel(0:0.1:0.3)
n2 = numel(0:0.1:1)
n3 = numel(0:0.01:1)
n4 = numel(1:0.2:2)
n5 = numel(0:0.1:0.9)
r = 0:0.1:0.3;
t1 = r(4) == 0.3
t2 = r(end) - 0.3
t3 = (0:0.1:1)(4) == 0.3
t4 = (0:0.1:1)(4) == 3 * 0.1
t5 = (0:0.1:1)(end) == 1
acc = 0;
for k = 1:10, acc += 0.1; end
t6 = acc == 1
t7 = sum(repmat(0.1, 1, 10)) == 1
t8 = numel(0:1/3:1)
t9 = (0:1/3:1)(end) == 1
t10 = numel(1:-0.1:0)
t11 = numel(0.1:0.1:0.5)
t12 = (0.1:0.1:0.5)(3) == 0.3
t13 = numel(0:0.7:2.1)
t14 = numel(-1:0.1:1)
t15 = (-1:0.1:1)(11)
t16 = numel(0:pi/4:pi)
t17 = numel(1e-3:1e-3:1e-2)
t18 = numel(0:0.05:0.15)
t19 = max(abs((0:0.1:1) - linspace(0, 1, 11))) < 1e-15
t20 = isequal(0:0.25:1, [0 0.25 0.5 0.75 1])
printf("done\n");
