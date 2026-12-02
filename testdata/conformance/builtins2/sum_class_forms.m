% class of sum/prod/cumsum results for each input class
try, a = sum(int8([100 100])), catch err, disp(err.message); end
try, class(sum(int8([100 100]))), catch err, disp(err.message); end
try, b = sum(uint8([200 200])), catch err, disp(err.message); end
try, c = sum(true(1, 5)), catch err, disp(err.message); end
try, class(sum(true(1, 5))), catch err, disp(err.message); end
try, d = sum('abc'), catch err, disp(err.message); end
try, class(sum('abc')), catch err, disp(err.message); end
try, f = sum(single([1.5 2.5])), catch err, disp(err.message); end
try, class(sum(single([1.5 2.5]))), catch err, disp(err.message); end
try, g = prod(int8([10 20])), catch err, disp(err.message); end
try, h = sum(int8([100 100]), 'double'), catch err, disp(err.message); end
try, class(sum(int8([100 100]), 'double')), catch err, disp(err.message); end
try, k = sum(int8([100 100]), 'native'), catch err, disp(err.message); end
try, m = sum([true true], 'native'), catch err, disp(err.message); end
try, class(sum([true true], 'native')), catch err, disp(err.message); end
try, n = sum(single([1 2]), 'double'), catch err, disp(err.message); end
try, class(sum(single([1 2]), 'double')), catch err, disp(err.message); end
try, p = cumsum(int8([100 20 30])), catch err, disp(err.message); end
try, q = cumsum([true true true]), catch err, disp(err.message); end
try, class(cumsum([true true true])), catch err, disp(err.message); end
try, r = cumprod(int8([10 10 10])), catch err, disp(err.message); end
try, s = prod(true(1, 3)), catch err, disp(err.message); end
try, class(prod(true(1, 3))), catch err, disp(err.message); end
try, t = sum({1, 2}), catch err, disp(err.message); end
try, u = mean(int8([1 2 4])), catch err, disp(err.message); end
try, class(mean(int8([1 2 4]))), catch err, disp(err.message); end
try, v = mean([true false true true]), catch err, disp(err.message); end
try, w = mean('abc'), catch err, disp(err.message); end
try, x = mean(single([1 2])), catch err, disp(err.message); end
try, class(mean(single([1 2]))), catch err, disp(err.message); end
try, y = sum([1+2i 3-1i]), catch err, disp(err.message); end
try, z = prod([1+2i 3-1i]), catch err, disp(err.message); end
printf("done\n");
