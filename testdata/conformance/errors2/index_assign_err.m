% invalid indexed assignments
x = [1 2 3];
try, x(0) = 1, catch err, disp(err.message); disp(err.identifier); end
try, x(-1) = 1, catch err, disp(err.message); end
try, x(1.5) = 1, catch err, disp(err.message); end
try, x(:) = [1 2], catch err, disp(err.message); disp(err.identifier); end
try, x(1:2) = [1 2 3], catch err, disp(err.message); end
try, x([1 2 3]) = [1 2], catch err, disp(err.message); end
A = zeros(2, 2);
try, A(:) = [1 2 3], catch err, disp(err.message); end
try, A(1, :) = [1 2 3], catch err, disp(err.message); end
try, A(:, 1) = [1 2 3], catch err, disp(err.message); end
try, A(3, 3, 3) = [1 2], catch err, disp(err.message); end
try, A(1:2, 1:2) = [1 2 3 4], catch err, disp(err.message); end
try, A(5) = 1, catch err, disp(err.message); end
try, x{1} = 1, catch err, disp(err.message); end
try, x.f = 1, catch err, disp(err.message); end
try, x(2) = 'a', catch err, disp(err.message); end
try, x(2) = {1}, catch err, disp(err.message); end
try, x(2) = struct('a', 1), catch err, disp(err.message); end
try, x('a') = 1; size(x), catch err, disp(err.message); end
x = [1 2 3];
x(1, 2, 3) = 1
A = zeros(2, 2);
A(:) = 7
A(:) = [1 2 3 4]
printf("done\n");
