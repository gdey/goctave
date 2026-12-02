% Doolittle LU decomposition by hand with verification
1;
function [L, U] = lu_doolittle(A)
  n = rows(A);
  L = eye(n);
  U = zeros(n);
  for k = 1:n
    for j = k:n
      U(k, j) = A(k, j) - L(k, 1:k-1) * U(1:k-1, j);
    end
    for i = k+1:n
      L(i, k) = (A(i, k) - L(i, 1:k-1) * U(1:k-1, k)) / U(k, k);
    end
  end
end
function x = lu_solve(L, U, b)
  n = numel(b);
  y = zeros(n, 1);
  for i = 1:n
    y(i) = b(i) - L(i, 1:i-1) * y(1:i-1);
  end
  x = zeros(n, 1);
  for i = n:-1:1
    x(i) = (y(i) - U(i, i+1:n) * x(i+1:n)) / U(i, i);
  end
end
A = [4 3 2; 8 8 5; 4 7 9];
[L, U] = lu_doolittle(A);
L = L + 0
U = U + 0
check = L * U
same = isequal(check, A)
istril(L), istriu(U)
x = lu_solve(L, U, [9; 21; 20]);
printf("x = %.6f %.6f %.6f\n", x);
printf("det = %g\n", prod(diag(U)));
B = [2 -1 0; -1 2 -1; 0 -1 2];
[L2, U2] = lu_doolittle(B);
for r = 1:3
  printf("%8.4f %8.4f %8.4f | %8.4f %8.4f %8.4f\n", L2(r, :), U2(r, :));
end
err = max(max(abs(L2 * U2 - B)));
printf("reconstruction error small: %d\n", err < 1e-12);
inverse = zeros(3);
for k = 1:3
  ek = zeros(3, 1);
  ek(k) = 1;
  inverse(:, k) = lu_solve(L2, U2, ek);
end
printf("%.4f %.4f %.4f\n", inverse');
round(inverse * 4)
printf("done\n");
