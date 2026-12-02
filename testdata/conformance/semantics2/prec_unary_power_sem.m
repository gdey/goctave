% precedence of unary minus / not versus power and transpose
a = [1 2; 3 4];
r1 = -2^2
r2 = 2^-2
r3 = 2^-2^2
r4 = -2^-2
r5 = (-2)^2
r6 = 2^3^2
r7 = -a'
r8 = !a'
r9 = -a.^2
r10 = 2.^-a
r11 = !0 == 1
r12 = !(0 == 1)
r13 = !1 == 0
r14 = -1^0.5
r15 = 2^-1^-1
r16 = +-+2
r17 = - -2
r18 = !!3
r19 = ~-1
r20 = -~1
r21 = 2^+2
r22 = 2*-3
try, eval('r23 = 2--3'), catch err, disp(err.message); end
r24 = 2-+-3
r25 = -[1 2 3](2)
r26 = !a(1, 2) + 1
r27 = -2 ^ 2 ^ -1
r28 = 4^-0.5
printf("done\n");
