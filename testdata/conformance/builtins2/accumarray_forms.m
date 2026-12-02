% accumarray small exact cases
try, a = accumarray([1; 2; 1], [10; 20; 30]), catch err, disp(err.message); end
try, b = accumarray([1; 2; 4], [10; 20; 30]), catch err, disp(err.message); end
try, c = accumarray([1 1; 2 2; 1 1], [10; 20; 30]), catch err, disp(err.message); end
try, d = accumarray([1; 2; 1], 1), catch err, disp(err.message); end
try, f = accumarray([1; 2; 1], [10; 20; 30], [4 1]), catch err, disp(err.message); end
try, g = accumarray([1; 2; 1], [10; 20; 30], [], @max), catch err, disp(err.message); end
try, h = accumarray([1; 2; 1], [10; 20; 30], [], @(v) {v}), catch err, disp(err.message); end
try, k = accumarray([1; 3], [5; 6], [], [], -1), catch err, disp(err.message); end
try, m = accumarray([1 2; 1 2; 2 1], [1; 2; 3]), catch err, disp(err.message); end
try, n = accumarray([1; 2; 1]', [10; 20; 30]), catch err, disp(err.message); end
try, p = accumarray([1 2 1], [10 20 30]), catch err, disp(err.message); end
try, q = accumarray([0; 1], [1; 2]), catch err, disp(err.message); end
try, r = accumarray([1; 2], [1; 2; 3]), catch err, disp(err.message); end
try, s = accumarray([1.5; 2], [1; 2]), catch err, disp(err.message); end
try, t = accumarray([1; 2; 1], [10; 20; 30], [1 4]), catch err, disp(err.message); end
try, u = accumarray([1; 2; 2; 3], [1; 2; 3; 4], [], @min), catch err, disp(err.message); end
try, v = accumarray([1; 2; 2], [1; 2; 3], [], @numel), catch err, disp(err.message); end
try, w = accumarray([1; 2; 2], [1; 2; 3], [], @prod), catch err, disp(err.message); end
try, x = accumarray({[1; 2; 1], [1; 1; 2]}, [10; 20; 30]), catch err, disp(err.message); end
try, y = accumarray([], []), catch err, disp(err.message); end
try, z = accumarray([1; 2; 1], [true; true; true]), catch err, disp(err.message); end
printf("done\n");
