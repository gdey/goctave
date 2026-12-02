% LU, QR and Cholesky checked through reconstruction
A = [4 3 2; 6 3 1; 2 5 7];
[L, U, P] = lu(A);
printf("%d\n", norm(P * A - L * U) < 1e-10);
printf("%d %d\n", isequal(tril(L), L), isequal(triu(U), U));
printf("%d\n", all(abs(diag(L) - 1) < 1e-12));
[Q, R] = qr(A);
printf("%d\n", norm(Q * R - A) < 1e-10);
printf("%d\n", norm(Q' * Q - eye(3)) < 1e-10);
printf("%d\n", norm(tril(R, -1)) < 1e-10);
S = [4 2; 2 3];
C = chol(S);
printf("%d\n", norm(C' * C - S) < 1e-10);
printf("%.4f %.4f %.4f %.4f\n", C(1, 1), C(1, 2), C(2, 1), C(2, 2));
try
  bad = chol([1 2; 2 1]);
catch
  disp("not positive definite");
end
[L2, U2] = lu(A);
printf("%d\n", norm(L2 * U2 - A) < 1e-10);
printf("%d\n", abs(abs(det(A)) - abs(prod(diag(U)))) < 1e-10);
