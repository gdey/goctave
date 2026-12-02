% matrix multiplication
A = [1 2; 3 4];
B = [5 6; 7 8];
disp(A * B);
disp(B * A);
disp(A * [1; 1]);
disp([1 1] * A);
v = [1 2 3];
printf("%d\n", v * v');
disp(v' * v);
disp(A * 2);
disp(A * eye(2));
C = [1 2 3; 4 5 6];
printf("%d %d\n", size(C * C'));
printf("%d %d\n", size(C' * C));
disp(C * C');
try
  D = C * C;
catch err
  disp(err.message);
end
printf("%d\n", isequal(A * B, B * A));
printf("%d\n", isequal((A * B) * A, A * (B * A)));
