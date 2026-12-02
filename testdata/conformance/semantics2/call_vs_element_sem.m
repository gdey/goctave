% function-call versus separate-element ambiguity inside brackets
1;
function r = cv_f(varargin)
  r = 10 + nargin;
end
x = [7 8 9];
try, r1 = [x (1)], catch err, disp(err.message); end
try, r2 = [x(1)], catch err, disp(err.message); end
try, r3 = [cv_f (1)], catch err, disp(err.message); end
try, r4 = [cv_f(1)], catch err, disp(err.message); end
try, r5 = [cv_f], catch err, disp(err.message); end
try, r6 = [cv_f, (1)], catch err, disp(err.message); end
try, r7 = {cv_f (1)}, catch err, disp(err.message); end
try, r8 = {x (1)}, catch err, disp(err.message); end
try, r9 = [x (1), 2], catch err, disp(err.message); end
try, r10 = [x' (1)], catch err, disp(err.message); end
try, r11 = [pi (1)], catch err, disp(err.message); end
try, r12 = [numel (x)], catch err, disp(err.message); end
try, r13 = [numel(x)], catch err, disp(err.message); end
try, r14 = [x (2:3)], catch err, disp(err.message); end
try, r15 = [x(2:3)], catch err, disp(err.message); end
try, r16 = [x {1}], catch err, disp(err.message); end
try, r17 = {x {1}}, catch err, disp(err.message); end
try, r18 = [cv_f (1) (2)], catch err, disp(err.message); end
try, r19 = (cv_f (1)), catch err, disp(err.message); end
try, r20 = cv_f (1), catch err, disp(err.message); end
try, r21 = x (2), catch err, disp(err.message); end
c = {4, 5};
try, r22 = [c {1}], catch err, disp(err.message); end
try, r23 = [c{1}], catch err, disp(err.message); end
try, r24 = {c {1}}, catch err, disp(err.message); end
try, r25 = [x (1) + 1], catch err, disp(err.message); end
try, r26 = [x (1)+1], catch err, disp(err.message); end
try, r27 = [x(1) +1], catch err, disp(err.message); end
try, r28 = [x(1) + 1], catch err, disp(err.message); end
try, r29 = [cv_f -1], catch err, disp(err.message); end
try, r30 = [cv_f - 1], catch err, disp(err.message); end
try, r31 = [x.^2 (1)], catch err, disp(err.message); end
try, eval('r32 = [x (end)]'), catch err, disp(err.message); end
s.a = [1 2];
try, r33 = [s.a (1)], catch err, disp(err.message); end
try, r34 = [s.a(1)], catch err, disp(err.message); end
try, r35 = [1 (2)], catch err, disp(err.message); end
try, r36 = [(1) (2)], catch err, disp(err.message); end
try, r37 = ['a' ('b')], catch err, disp(err.message); end
printf("done\n");
