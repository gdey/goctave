% deletion, colon assignment and growth forms
m = magic(4);
m(2, :) = []
m(:, [1 3]) = []
x = [1 2 3; 4 5 6];
x(:) = 5
x(:) = 1:6
x(:, end+1) = [7; 8]
x(end+1, :) = 0
x(1, :) = []
a.b{2}(3) = 7
a.b{2}
y = 1:5;
y([1 end]) = []
y(y > 3) = []
try, y(:) = [], catch err, disp(err.message); end
size(y)
z = 1:5;
try, z([]) = [], catch err, disp(err.message); end
try, z(logical([0 0 0 0 0])) = [], catch err, disp(err.message); end
w = [1 2; 3 4];
w(:, :) = 9
w(3, 3) = 1
try, w(2, :) = [1 2], catch err, disp(err.message); end
try, w(:, 1) = [], catch err, disp(err.message); end
try, w(:) = [], catch err, disp(err.message); end
try, size(w), catch err, disp(err.message); end
try, v = 1:3; v(5:6) = [1 2], catch err, disp(err.message); end
try, v = 1:3; v(2, :) = 4, catch err, disp(err.message); end
try, v = 1:3; v(:, 2) = [], catch err, disp(err.message); end
try, v = (1:3)'; v(2) = [], catch err, disp(err.message); end
try, v = eye(3); v(2, 2) = [], catch err, disp(err.message); end
try, v = eye(3); v(5) = [], catch err, disp(err.message); end
printf("done\n");
