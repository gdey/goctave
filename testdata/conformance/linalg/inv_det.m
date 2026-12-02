% inverse and determinant
A = [4 7; 2 6];
Ai = inv(A);
printf("%.4f %.4f %.4f %.4f\n", Ai(1, 1), Ai(1, 2), Ai(2, 1), Ai(2, 2));
printf("%.4f\n", det(A));
printf("%.4f\n", det(magic(3)));
printf("%.4f\n", det(eye(3)));
printf("%d\n", norm(Ai * A - eye(2)) < 1e-12);
printf("%d\n", abs(det([1 2; 2 4])) < 1e-12);
printf("%.4f\n", det([2 0; 0 3]));
printf("%.4f\n", det(A) * det(Ai));
B = [1 2; 3 4];
Bi = inv(B);
printf("%.4f %.4f %.4f %.4f\n", Bi(1, 1), Bi(1, 2), Bi(2, 1), Bi(2, 2));
printf("%.4f\n", det(B'));
printf("%.4f\n", det(2 * B));
printf("%.4f\n", det(5));
printf("%d\n", norm(inv(inv(B)) - B) < 1e-10);
