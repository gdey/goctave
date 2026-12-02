% conv, deconv, polyder, polyint
a = conv([1 2], [1 3])
b = conv([1 2 3], [1 1 1])
c = conv([1; 2], [1 3])
d = conv([1 2], [1; 3])
f = conv(2, [1 2 3])
g = polyder([1 2 3])
h = polyder([5])
k = polyint([3 2 1])
m = polyder([1 0 0 0])
try, [q, r] = deconv([1 5 6], [1 2]), catch err, disp(err.message); end
try, [q, r] = deconv([1 5 7], [1 2]), catch err, disp(err.message); end
try, [q, r] = deconv([1 2], [1 2 3]), catch err, disp(err.message); end
try, n = deconv([2 4 6], 2), catch err, disp(err.message); end
try, p = conv([1 2 3], [1 2 3], 'same'), catch err, disp(err.message); end
try, s = conv([1 2 3], [1 2 3], 'valid'), catch err, disp(err.message); end
try, t = conv([1 2 3 4], [1 1], 'valid'), catch err, disp(err.message); end
try, u = conv([], [1 2]), catch err, disp(err.message); end
try, v = conv([1 2], []), catch err, disp(err.message); end
try, w = conv([1 2; 3 4], [1 2]), catch err, disp(err.message); end
try, x = polyder([]), catch err, disp(err.message); end
try, y = polyder([1 2], [1 3]), catch err, disp(err.message); end
try, [nq, dq] = polyder([1 2], [1 3]), catch err, disp(err.message); end
try, z = polyint([3 2 1], 5), catch err, disp(err.message); end
try, polyint([]), catch err, disp(err.message); end
try, polyint(6), catch err, disp(err.message); end
try, polyder(polyint([3 2 1])), catch err, disp(err.message); end
try, conv(int8([1 2]), int8([1 3])), catch err, disp(err.message); end
try, conv([1+1i 2], [1 1i]), catch err, disp(err.message); end
try, deconv([1 2], 0), catch err, disp(err.message); end
try, conv2([1 2; 3 4], [1 1]), catch err, disp(err.message); end
try, conv([1 2 3], [0 1 0], 'full'), catch err, disp(err.message); end
try, polyval(conv([1 2], [1 3]), 1), catch err, disp(err.message); end
printf("done\n");
