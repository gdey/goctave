% mat2str on matrices, precisions, classes
try, a = mat2str([1 2 3]), catch err, disp(err.message); end
try, b = mat2str([1 2; 3 4]), catch err, disp(err.message); end
try, c = mat2str([1; 2; 3]), catch err, disp(err.message); end
try, d = mat2str(5), catch err, disp(err.message); end
try, f = mat2str([]), catch err, disp(err.message); end
try, g = mat2str(zeros(0, 3)), catch err, disp(err.message); end
try, h = mat2str([1.5 -2.5]), catch err, disp(err.message); end
try, k = mat2str(pi), catch err, disp(err.message); end
try, m = mat2str(pi, 4), catch err, disp(err.message); end
try, n = mat2str([pi exp(1)], 3), catch err, disp(err.message); end
try, p = mat2str([true false]), catch err, disp(err.message); end
try, q = mat2str(true), catch err, disp(err.message); end
try, r = mat2str([1+2i 3-4i]), catch err, disp(err.message); end
try, s = mat2str(1i), catch err, disp(err.message); end
try, t = mat2str(int8([1 2 3])), catch err, disp(err.message); end
try, u = mat2str(int8([1 2 3]), 'class'), catch err, disp(err.message); end
try, v = mat2str(single(pi)), catch err, disp(err.message); end
try, w = mat2str(single(pi), 'class'), catch err, disp(err.message); end
try, x = mat2str([1 2; 3 4], 'class'), catch err, disp(err.message); end
try, y = mat2str('abc'), catch err, disp(err.message); end
try, z = mat2str({1}), catch err, disp(err.message); end
try, mat2str([NaN Inf -Inf]), catch err, disp(err.message); end
try, mat2str(1e10), catch err, disp(err.message); end
try, mat2str(1e-5), catch err, disp(err.message); end
try, mat2str(0.1), catch err, disp(err.message); end
try, mat2str(1/3), catch err, disp(err.message); end
try, mat2str([0.1 0.2; 0.3 0.4]), catch err, disp(err.message); end
try, mat2str(123456789.123), catch err, disp(err.message); end
try, mat2str(1e15), catch err, disp(err.message); end
try, mat2str(1e16), catch err, disp(err.message); end
try, mat2str(-0), catch err, disp(err.message); end
try, mat2str([1.5+2.5i 3], 2), catch err, disp(err.message); end
try, mat2str(pi, [4 2]), catch err, disp(err.message); end
try, mat2str(true(2, 2)), catch err, disp(err.message); end
try, mat2str(logical([1 0; 0 1]), 'class'), catch err, disp(err.message); end
try, mat2str(uint8(200)), catch err, disp(err.message); end
try, mat2str(['ab'; 'cd']), catch err, disp(err.message); end
try, mat2str(zeros(2, 0)), catch err, disp(err.message); end
try, mat2str(ones(2, 2, 2)), catch err, disp(err.message); end
try, mat2str(1:5), catch err, disp(err.message); end
try, mat2str((1:3)'), catch err, disp(err.message); end
try, mat2str(100000), catch err, disp(err.message); end
try, mat2str(123456), catch err, disp(err.message); end
printf("done\n");
