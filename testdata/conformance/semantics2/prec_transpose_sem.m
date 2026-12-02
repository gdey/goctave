% transpose versus power, product and element-wise chains
a = [1 2; 3 4]; b = [5 6; 7 8];
r1 = a' * b'
r2 = (a * b)'
r3 = a'^2
r4 = a^2'
r5 = a.^b'
r6 = a.^2.^2
r7 = 2.^a.^2
r8 = a'.^2
r9 = a.' * b
r10 = a(1, :)'
r11 = a(:, 1)''
r12 = [1 2 3]' * [1 2 3]
r13 = [1 2 3] * [1 2 3]'
r14 = a * b'(1, :)'
r15 = 2 * a'
r16 = a' + b'
r17 = -a' * 2
r18 = a'(2)
r19 = a(2)'
r20 = (a')(1, 2)
r21 = a.^-1
r22 = a ./ b'
r23 = a .* b' - 1
r24 = 2 .^ [1 2]'
printf("done\n");
