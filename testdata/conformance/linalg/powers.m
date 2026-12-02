% matrix power versus element-wise power
A = [1 2; 3 4];
disp(A^2);
disp(A .^ 2);
disp(2 .^ A);
disp(A^3);
disp(full(A^0));
P = A^-1;
printf("%.4f %.4f %.4f %.4f\n", P(1, 1), P(1, 2), P(2, 1), P(2, 2));
printf("%d\n", isequal(A^2, A * A));
printf("%d\n", isequal(A .^ 2, A .* A));
D = [2 0; 0 3];
disp(D^3);
printf("%d\n", norm(A^2 * A^-2 - eye(2)) < 1e-10);
disp(A .^ [1 2; 2 1]);
disp(mpower(A, 2));
