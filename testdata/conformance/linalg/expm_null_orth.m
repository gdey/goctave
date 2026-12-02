% expm, null, orth
printf("%d\n", norm(expm(zeros(2)) - eye(2)) < 1e-12);
printf("%d\n", norm(expm([0 1; 0 0]) - [1 1; 0 1]) < 1e-12);
E = expm([1 0; 0 2]);
printf("%.4f %.4f\n", E(1, 1), E(2, 2));
N = null([1 1; 1 1]);
printf("%d %d\n", size(N));
printf("%.4f\n", abs(N(1)));
printf("%d\n", norm([1 1; 1 1] * N) < 1e-10);
printf("%d %d\n", size(null(eye(2))));
O = orth([1 1; 1 1]);
printf("%d %d\n", size(O));
printf("%.4f\n", abs(O(1)));
printf("%d %d\n", size(orth(eye(3))));
printf("%.4f\n", expm(1));
