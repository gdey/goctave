% mode, std, var on small exact inputs
a = mode([1 2 2 3 3])
b = mode([3 3 1 1 2])
[m, f] = mode([1 2 2 3 3 3])
[m, f, c] = mode([1 1 2 2])
d = mode([1 2; 1 3; 2 3])
g = var([1 2 3 4])
h = std([2 4 4 4 5 5 7 9])
k = var([1 2 3 4], 1)
m2 = std([2 4 4 4 5 5 7 9], 1)
n = var([1 2; 3 4])
p = var([1 2; 3 4], 0, 2)
q = std([1 2; 3 5])
try, r = mode([]), catch err, disp(err.message); end
try, s = var([]), catch err, disp(err.message); end
try, t = std([]), catch err, disp(err.message); end
try, u = var(5), catch err, disp(err.message); end
try, v = std(5), catch err, disp(err.message); end
try, w = mode(5), catch err, disp(err.message); end
try, x = var(zeros(0, 3)), catch err, disp(err.message); end
try, y = std(zeros(1, 0)), catch err, disp(err.message); end
try, z = mode([1 NaN NaN]), catch err, disp(err.message); end
try, var([1 NaN 3]), catch err, disp(err.message); end
try, var(int8([1 2 3 4])), catch err, disp(err.message); end
try, std(single([1 2 3 4])), catch err, disp(err.message); end
try, class(std(single([1 2 3 4]))), catch err, disp(err.message); end
try, var([true false]), catch err, disp(err.message); end
try, mode('hello'), catch err, disp(err.message); end
try, mode({1}), catch err, disp(err.message); end
try, var([1 2 3 4], [1 1 1 1]), catch err, disp(err.message); end
try, var([1 2 3 4], [0.1 0.2 0.3 0.4]), catch err, disp(err.message); end
try, std([1 2; 3 4], 0, 3), catch err, disp(err.message); end
try, mode([1 2; 3 4], 2), catch err, disp(err.message); end
try, range_free = max([1 5 3]) - min([1 5 3]), catch err, disp(err.message); end
printf("done\n");
