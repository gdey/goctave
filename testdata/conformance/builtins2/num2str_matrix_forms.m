% num2str on matrices: column spacing for ints, non-ints, mixed, negative
try, a = num2str([1 2 3]), catch err, disp(err.message); end
try, b = num2str([10 200 3000]), catch err, disp(err.message); end
try, c = num2str([1 2; 3 4]), catch err, disp(err.message); end
try, d = num2str([1.5 2.5]), catch err, disp(err.message); end
try, f = num2str([1.5 2.25; 3 4]), catch err, disp(err.message); end
try, g = num2str([-1 2 -3]), catch err, disp(err.message); end
try, h = num2str([1; 2; 3]), catch err, disp(err.message); end
try, k = num2str([1 10; 100 1000]), catch err, disp(err.message); end
try, m = num2str([0.1 0.22 0.333]), catch err, disp(err.message); end
try, n = num2str([1 2.5 1000]), catch err, disp(err.message); end
try, p = num2str([1e10 1]), catch err, disp(err.message); end
try, q = num2str([1e-5 1]), catch err, disp(err.message); end
try, r = num2str([NaN 1 Inf]), catch err, disp(err.message); end
try, s = num2str([1 NaN; -Inf 4]), catch err, disp(err.message); end
try, t = num2str([true false true]), catch err, disp(err.message); end
try, u = num2str(int8([1 -2 3])), catch err, disp(err.message); end
try, v = num2str(uint8([1 2; 30 255])), catch err, disp(err.message); end
try, w = num2str([1+2i 3-4i]), catch err, disp(err.message); end
try, x = num2str([1.5+2i; 3]), catch err, disp(err.message); end
try, y = num2str(1:5), catch err, disp(err.message); end
try, z = num2str((1:3)'), catch err, disp(err.message); end
try, size(num2str([1 2; 3 4])), catch err, disp(err.message); end
try, size(num2str([1.5 2.5; 3.5 4.5])), catch err, disp(err.message); end
try, num2str([pi; exp(1)]), catch err, disp(err.message); end
try, num2str([pi exp(1)], 3), catch err, disp(err.message); end
try, num2str([1 2 3], '%d'), catch err, disp(err.message); end
try, num2str([1 2 3], '%d '), catch err, disp(err.message); end
try, num2str([1 2 3], '%d,'), catch err, disp(err.message); end
try, num2str([1 2; 3 4], '%d'), catch err, disp(err.message); end
try, num2str([1 2; 3 4], '%3d'), catch err, disp(err.message); end
try, num2str(zeros(0, 3)), catch err, disp(err.message); end
try, size(num2str(zeros(0, 3))), catch err, disp(err.message); end
try, num2str(single([1.5 2.5])), catch err, disp(err.message); end
try, num2str([0.001 1000]), catch err, disp(err.message); end
try, num2str([100000 1.5]), catch err, disp(err.message); end
try, num2str(magic(3)), catch err, disp(err.message); end
try, num2str(-magic(3)), catch err, disp(err.message); end
try, num2str([99999 100000]), catch err, disp(err.message); end
try, double(num2str([1 2 3])), catch err, disp(err.message); end
printf("done\n");
