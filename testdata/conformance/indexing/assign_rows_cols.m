% assigning to ranges, rows, columns and blocks
x = 1:6;
x(2:4) = 0;
disp(x);
A = zeros(3);
A(2, :) = [7 8 9];
A(:, 1) = 1;
disp(A);
A(1:2, 2:3) = [5 6; 7 8];
disp(A);
A([1 3], :) = A([3 1], :);
disp(A);
A(A == 0) = -1;
disp(A);
x([1 end]) = [100 200];
disp(x);
A(2, :) = 0;
disp(A);
try
  x(1:2) = [1 2 3];
catch err
  disp(err.message);
end
v = [1 2 3];
v([1 1 2]) = [5 6 7];
disp(v);
