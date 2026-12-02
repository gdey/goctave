% precedence of the colon operator against arithmetic, comparison, transpose
a = [2 5];
r1 = 1:3'
r2 = (1:3)'
r3 = 1:3 + 1
r4 = (1:3) + 1
r5 = a(1):a(2)
r6 = 1:2*3
r7 = 1:2:3*3
r8 = 2*1:3
r9 = 1:3 == 1:3
r10 = 1:3 > 2
r11 = -1:1
r12 = -(1:3)
r13 = 1:-1
r14 = 1:3'
r15 = [1:3]'
r16 = 1:1+1:5
r17 = 5:-1:1+2
r18 = 1:3 & 1
r19 = !1:3
r20 = 1:numel(a)+1
r21 = 0:1/4:1
r22 = 2^1:2^2
r23 = (1:3)(2)
r24 = 1:a(2)-1
r25 = 1:3 * 2
r26 = [1:3] * 2
r27 = 1 : 3
r28 = 1:3:10
printf("done\n");
