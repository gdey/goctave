% dot and cross products
a = dot([1 2 3], [4 5 6])
b = dot([1; 2; 3], [4; 5; 6])
try, c = dot([1 2 3], [4; 5; 6]), catch err, disp(err.message); end
d = cross([1 0 0], [0 1 0])
f = cross([1; 0; 0], [0; 1; 0])
g = cross([1 2 3], [4 5 6])
h = dot([1 2; 3 4], [1 2; 3 4])
k = dot([1 2; 3 4], [1 2; 3 4], 2)
m = dot([1+1i 2], [1 2i])
try, n = dot([1 2 3], [1 2]), catch err, disp(err.message); end
try, p = cross([1 2], [3 4]), catch err, disp(err.message); end
try, q = cross([1 0 0], [0; 1; 0]), catch err, disp(err.message); end
try, r = dot(int8([1 2 3]), int8([4 5 6])), catch err, disp(err.message); end
try, s = dot([1 2 3], 2), catch err, disp(err.message); end
try, t = dot([], []), catch err, disp(err.message); end
try, u = cross([1 2 3; 4 5 6], [6 5 4; 3 2 1]), catch err, disp(err.message); end
try, v = cross([1 2 3; 4 5 6]', [6 5 4; 3 2 1]'), catch err, disp(err.message); end
try, w = dot(single([1 2]), [3 4]), catch err, disp(err.message); end
try, class(dot(single([1 2]), [3 4])), catch err, disp(err.message); end
try, x = dot('ab', 'cd'), catch err, disp(err.message); end
try, y = dot([true true], [true true]), catch err, disp(err.message); end
try, z = cross([1 2 3], [1 2 3]), catch err, disp(err.message); end
try, dot(1:3, 1:3) == sumsq(1:3), catch err, disp(err.message); end
try, kron([1 2 3], [1; 1]), catch err, disp(err.message); end
printf("done\n");
