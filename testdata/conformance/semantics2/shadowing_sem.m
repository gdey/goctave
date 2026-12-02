% variables shadowing functions and constants
sum = 3;
r1 = sum(1)
try, r2 = sum([1 1]), catch err, disp(err.message); end
try, r3 = sum(2), catch err, disp(err.message); end
clear sum
r4 = sum([1 2 3])
pi = 3;
r5 = pi
r6 = 2 * pi
clear pi
r7 = pi > 3.14
i = 5;
r8 = i
r9 = 2i
r10 = 2 * i
r11 = 1 + i
r12 = 1 + 1i
clear i
r13 = i
e = 2;
r14 = e
r15 = 1e2
r16 = e^2
clear e
r17 = e > 2.7
Inf = 0;
r18 = Inf
r19 = -Inf
clear Inf
r20 = Inf
numel = @(x) 99;
r21 = numel([1 2 3])
clear numel
r22 = numel([1 2 3])
size = [7 8 9];
r23 = size(2)
try, r24 = size(size), catch err, disp(err.message); end
clear size
r25 = size([1 2 3])
ans = 5;
3 + 4;
r26 = ans
true = 0;
r27 = true
clear true
r28 = true
disp = 1;
r29 = disp
clear disp
disp('disp restored');
x.sin = 1;
r30 = x.sin
r31 = sin(0)
max = [4 5 6];
r32 = max(end)
clear max
r33 = max([4 5 6])
printf("done\n");
