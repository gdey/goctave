% zero, negative, fractional, complex and other invalid subscripts
x = [10 20 30];
try, x(0), catch err, disp(err.message); disp(err.identifier); end
try, x(-1), catch err, disp(err.message); disp(err.identifier); end
try, x(1.5), catch err, disp(err.message); disp(err.identifier); end
try, x(2.0000001), catch err, disp(err.message); end
try, x(1 + 2i), catch err, disp(err.message); end
try, x(NaN), catch err, disp(err.message); end
try, x(Inf), catch err, disp(err.message); end
try, x(-Inf), catch err, disp(err.message); end
try, x([1 0 2]), catch err, disp(err.message); end
try, x([1 -2]), catch err, disp(err.message); end
try, x({1}), catch err, disp(err.message); end
try, x(struct('a', 1)), catch err, disp(err.message); end
try, x('a'), catch err, disp(err.message); end
try, x(@sin), catch err, disp(err.message); end
try, x(1, 0), catch err, disp(err.message); end
try, x(0, 0), catch err, disp(err.message); end
try, x(1, 1.5), catch err, disp(err.message); end
try, x(int8(0)), catch err, disp(err.message); end
try, x(1e10), catch err, disp(err.message); end
x(int8(2))
x(single(3))
x(true)
printf("done\n");
