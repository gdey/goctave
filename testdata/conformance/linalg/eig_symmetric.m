% eigenvalues of symmetric matrices
e1 = sort(eig([2 1; 1 2]));
printf("%.6f %.6f\n", e1);
e2 = sort(eig([2 0; 0 3]));
printf("%.6f %.6f\n", e2);
T = [2 -1 0; -1 2 -1; 0 -1 2];
e3 = sort(eig(T));
printf("%.6f %.6f %.6f\n", e3);
[V, D] = eig(T);
printf("%d\n", norm(T * V - V * D) < 1e-10);
printf("%d\n", norm(V' * V - eye(3)) < 1e-10);
printf("%d\n", abs(sum(e3) - trace(T)) < 1e-10);
printf("%d\n", abs(prod(e3) - det(T)) < 1e-10);
printf("%d %d\n", size(D));
printf("%d\n", isreal(e3));
e4 = sort(eig([4 1; 2 3]));
printf("%.6f %.6f\n", e4);
printf("%d %d\n", size(eig(T)));
