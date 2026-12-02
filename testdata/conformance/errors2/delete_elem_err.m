% invalid element deletions
x = [1 2 3 4];
try, x(7) = [], catch err, disp(err.message); disp(err.identifier); end
try, x(0) = [], catch err, disp(err.message); end
try, x(1.5) = [], catch err, disp(err.message); end
A = magic(3);
try, A(1, 2) = [], catch err, disp(err.message); disp(err.identifier); end
try, A(1:2, 1:2) = [], catch err, disp(err.message); end
try, A(4, :) = [], catch err, disp(err.message); end
try, A(:, 5) = [], catch err, disp(err.message); end
try, A(10) = [], catch err, disp(err.message); end
try, A(1, 1, 2) = [], catch err, disp(err.message); end
B = magic(3);
B(:, :) = []
B = magic(3);
B(1:3, 2) = []
B = magic(3);
B([], :) = []
B = magic(3);
B(2) = []
c = {1, 2, 3};
try, c(5) = [], catch err, disp(err.message); end
try, c{5} = [], catch err, disp(err.message); end
c
try, x(2) = zeros(0, 3), catch err, disp(err.message); end
try, x(2) = '', catch err, disp(err.message); end
try, x(2) = {}, catch err, disp(err.message); end
x
s = struct('a', {1, 2, 3});
try, s(5) = [], catch err, disp(err.message); end
s(2) = [];
size(s)
printf("done\n");
