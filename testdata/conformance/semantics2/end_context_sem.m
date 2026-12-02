% end in different indexing contexts
x = [10 20 30 40];
A = magic(4);
c = {1, {2, [3 4 5]}};
r1 = x(end)
r2 = A(end, end)
r3 = c{end}{end}
r4 = x(min(end, 10))
r5 = x(end/2)
r6 = A(end)
r7 = A(end, 1)
r8 = A(1, end)
r9 = c{end}{end}(end)
r10 = x(end - 1:end)
r11 = x(x(1) / 10:end)
r12 = A(end - 1, end - 1)
r13 = x(numel(x(1:end - 1)))
r14 = x(end)(end)
s.v = [5 6 7];
r15 = s.v(end)
t = struct('v', {1, [8 9]});
r16 = t(end).v(end)
r17 = A(:, end)(end)
r18 = 'hello'(end)
f = @(v) v * 2;
try, eval('f(end)'), catch err, disp(err.message); end
try, eval('x(end + 1)'), catch err, disp(err.message); end
try, r19 = x(end / 3), catch err, disp(err.message); end
try, r20 = x(end * 0 + 1), catch err, disp(err.message); end
try, r21 = A(end, end, end), catch err, disp(err.message); end
try, r22 = x(1, end), catch err, disp(err.message); end
try, r23 = x(end, 1), catch err, disp(err.message); end
try, r24 = x(end, end), catch err, disp(err.message); end
try, r25 = c{1}(end), catch err, disp(err.message); end
try, r26 = x(length(x(end:end))), catch err, disp(err.message); end
try, r27 = A(end:-1:1, 1)', catch err, disp(err.message); end
printf("done\n");
