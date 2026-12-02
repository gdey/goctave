% automatic broadcasting between different shapes
row = [1 2 3]; col = [10; 20];
r1 = row + col
r2 = col + row
r3 = row .* col
r4 = col - row
r5 = row == col
r6 = max(row, col)
r7 = [1 2; 3 4] + [10 20]
r8 = [1 2; 3 4] + [10; 20]
r9 = [1 2; 3 4] .* [1; 0]
r10 = ones(2, 3) + (1:3)
r11 = (1:3)' * ones(1, 2) + [1 2]
r12 = size(ones(2, 1, 3) + ones(1, 4, 1))
r13 = size(ones(2, 3) + ones(2, 3, 2))
r14 = row > col
r15 = atan2(col, row) > 0
r16 = mod(row, col)
r17 = row .^ col
try, r18 = bitand(row, [1; 3]), catch err, disp(err.message); end
r19 = size(zeros(0, 3) + ones(1, 3))
r20 = size(zeros(0, 3) + 1)
r21 = size(zeros(3, 0) + ones(3, 1))
r22 = size(zeros(1, 0) + ones(3, 1))
r23 = row & col
r24 = min(col, row)
r25 = hypot(row * 0, col)
try, r26 = [1 2 3] + [1 2], catch err, disp(err.message); end
try, r27 = [1 2; 3 4] + [1 2 3], catch err, disp(err.message); end
try, r28 = ones(2, 3) + ones(3, 2), catch err, disp(err.message); end
try, r29 = size(zeros(0, 3) + ones(2, 1)), catch err, disp(err.message); end
try, r30 = ones(2, 3) + ones(2, 1, 2); size(r30), catch err, disp(err.message); end
try, r31 = row * col, catch err, disp(err.message); end
try, r32 = col * row, catch err, disp(err.message); end
try, r33 = 'abc' + [1; 2], catch err, disp(err.message); end
try, r34 = int8(row) + int8(col), catch err, disp(err.message); end
try, r35 = row + true(2, 1), catch err, disp(err.message); end
try, x = row; x += col, catch err, disp(err.message); end
try, x = [1 2; 3 4]; eval('x .*= [1 2]'), catch err, disp(err.message); end
try, r36 = plus(row, col), catch err, disp(err.message); end
try, r37 = bsxfun(@plus, row, col), catch err, disp(err.message); end
try, r38 = row' + row, catch err, disp(err.message); end
printf("done\n");
