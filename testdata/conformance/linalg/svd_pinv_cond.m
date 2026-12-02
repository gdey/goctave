% singular values, pseudo-inverse, condition number
printf("%g %g\n", svd([3 0; 0 4]));
s = svd([1 2; 3 4]);
printf("%.4f %.4f\n", s);
A = [1 2; 3 4; 5 6];
[U, S, V] = svd(A);
printf("%d\n", norm(U * S * V' - A) < 1e-10);
printf("%d %d | %d %d | %d %d\n", size(U), size(S), size(V));
Ap = pinv(A);
printf("%d %d\n", size(Ap));
printf("%d\n", norm(A * Ap * A - A) < 1e-10);
printf("%d\n", norm(Ap * A - eye(2)) < 1e-10);
printf("%.4f %.4f %.4f\n", Ap(1, :));
printf("%g\n", cond(eye(3)));
printf("%.4f\n", cond([1 2; 3 4]));
printf("%d\n", sum(svd(A) > 1e-10));
printf("%d\n", abs(norm([1 2; 3 4]) - max(svd([1 2; 3 4]))) < 1e-12);
