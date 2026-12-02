% meshgrid and ndgrid outputs
[X, Y] = meshgrid(1:3, 1:2)
[A, B] = ndgrid(1:3, 1:2)
[X2, Y2] = meshgrid(1:2)
X1 = meshgrid(1:3, 1:2)
A1 = ndgrid(1:3, 1:2)
try, [X3, Y3, Z3] = meshgrid(1:2, 1:2, 1:2); catch err, disp(err.message); end
try, size(X3), catch err, disp(err.message); end
try, Z3, catch err, disp(err.message); end
try, [P, Q] = meshgrid([1 2], []), catch err, disp(err.message); end
try, [P, Q] = meshgrid(5, 6), catch err, disp(err.message); end
try, [P, Q] = meshgrid([1; 2], [3 4]), catch err, disp(err.message); end
try, [P, Q] = meshgrid('ab', 'cd'), catch err, disp(err.message); end
try, [P, Q] = meshgrid(int8(1:2), int8(1:2)), catch err, disp(err.message); end
try, class(P), catch err, disp(err.message); end
try, [P, Q] = ndgrid(1:2), catch err, disp(err.message); end
try, [P, Q, R] = ndgrid(1:2, 1:3, 1:2); catch err, disp(err.message); end
try, size(P), catch err, disp(err.message); end
try, P = ndgrid(1:3), catch err, disp(err.message); end
try, [P, Q] = meshgrid(0:0.5:1, [10 20]), catch err, disp(err.message); end
try, [P, Q] = meshgrid({1}, 2), catch err, disp(err.message); end
try, meshgrid(), catch err, disp(err.message); end
try, [P, Q] = meshgrid(1:2, 1:2, 1:2); catch err, disp(err.message); end
try, size(Q), catch err, disp(err.message); end
try, X + Y, catch err, disp(err.message); end
try, X .* Y, catch err, disp(err.message); end
printf("done\n");
