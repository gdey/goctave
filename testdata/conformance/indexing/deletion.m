% deleting elements with = []
x = 1:6;
x(2) = [];
disp(x);
x([1 end]) = [];
disp(x);
x(x > 4) = [];
disp(x);
A = [1 2 3; 4 5 6; 7 8 9];
A(:, 1) = [];
disp(A);
A(2, :) = [];
disp(A);
c = (1:4)';
c(2) = [];
printf("%d %d\n", size(c));
y = 1:3;
y([]) = [];
printf("%d\n", numel(y));
s = 'hello';
s([1 end]) = [];
disp(s);
cc = {1, 2, 3};
cc(2) = [];
printf("%d %d\n", numel(cc), cc{2});
try
  A(1, 1) = [];
catch err
  disp("caught");
end
q = 1:5;
q(logical([1 0 1 0 0])) = [];
disp(q);
q(1:end) = [];
printf("%d %d\n", size(q));
