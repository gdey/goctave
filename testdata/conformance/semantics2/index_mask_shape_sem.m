% logical mask indexing: result shapes for each source/mask shape
row = [10 20 30 40];
col = [10; 20; 30; 40];
M = [1 2 3; 4 5 6];
r1 = row(logical([1 0 1 0]))
r2 = row(logical([1 0 1 0])')
r3 = col(logical([1 0 1 0]))
r4 = col(logical([1 0 1 0])')
r5 = M(M > 2)
r6 = M(logical([1 0 1; 0 1 0]))
r7 = M(logical([1 0 1 0 1 0]))
r8 = M(logical([1 0 1 0 1 0])')
r9 = M(logical([1 0]), :)
r10 = M(:, logical([1 0 1]))
r11 = M(logical([0 1]), logical([0 1 1]))
r12 = row(row > 100)
r13 = col(col > 100)
r14 = M(M > 100)
size(row(row > 100))
size(col(col > 100))
size(M(M > 100))
r15 = row(true)
r16 = row(false)
size(row(false))
r17 = row(logical([1 0 1]))
r18 = row(true(1, 4))
r19 = M(true(2, 3))'
r20 = M(false(2, 3))
size(M(false(2, 3)))
s = 7;
r21 = s(true)
r22 = s(false)
size(s(false))
try, r23 = s(logical([1 1]')), catch err, disp(err.message); end
try, r24 = s(logical([1 1])), catch err, disp(err.message); end
try, r25 = row(logical([0 0 0 0 1])), catch err, disp(err.message); end
r26 = M(logical([1 1]), 2)'
x = 1:5;
x(logical([1 0 1 0 1])) = 0
x(x == 0) = [7 8 9]
y = 1:3;
y(logical([0 0 0 0 1])) = 9
try, y(logical([1 1])) = [5 6 7], catch err, disp(err.message); end
printf("done\n");
