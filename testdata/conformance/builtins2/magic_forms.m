% magic squares displayed
try, a = magic(3), catch err, disp(err.message); end
try, b = magic(4), catch err, disp(err.message); end
try, c = magic(5), catch err, disp(err.message); end
try, d = magic(6), catch err, disp(err.message); end
try, f = magic(1), catch err, disp(err.message); end
try, g = magic(2), catch err, disp(err.message); end
try, h = magic(0), catch err, disp(err.message); end
try, k = magic(-1), catch err, disp(err.message); end
try, m = magic(2.5), catch err, disp(err.message); end
try, n = magic(3, 3), catch err, disp(err.message); end
try, p = sum(magic(4)), catch err, disp(err.message); end
try, q = sum(magic(4), 2)', catch err, disp(err.message); end
try, r = trace(magic(4)), catch err, disp(err.message); end
try, s = sum(diag(fliplr(magic(4)))), catch err, disp(err.message); end
try, t = magic(8)(1, :), catch err, disp(err.message); end
try, u = magic(7)(end, :), catch err, disp(err.message); end
try, v = class(magic(3)), catch err, disp(err.message); end
try, w = magic(int8(3)), catch err, disp(err.message); end
try, x = magic('a'), catch err, disp(err.message); end
try, y = magic(3)', catch err, disp(err.message); end
try, z = max(magic(10)(:)), catch err, disp(err.message); end
try, isequal(sort(magic(6)(:))', 1:36), catch err, disp(err.message); end
try, magic(4)(2:3, 2:3), catch err, disp(err.message); end
try, magic(3)(:)', catch err, disp(err.message); end
try, magic(3) * magic(3), catch err, disp(err.message); end
try, magic(3) .* eye(3), catch err, disp(err.message); end
try, rank(magic(3)), catch err, disp(err.message); end
printf("done\n");
