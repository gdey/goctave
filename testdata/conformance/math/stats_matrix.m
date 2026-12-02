% statistics on matrices
A = [1 2; 3 4; 5 9];
disp(mean(A));
disp(median(A));
printf("%.4f %.4f\n", std(A));
printf("%.4f %.4f\n", var(A));
printf("%.4f %.4f\n", var(A, 1));
printf("%.4f %.4f %.4f\n", std(A, 0, 2));
printf("%d\n", mode([1 2 2 3 3]));
printf("%g %g\n", median([3 1 2]), median([4 1 3 2]));
disp(max(A) - min(A));
printf("%g %g %g\n", mean(A, 2));
disp(mode([1 1 2; 3 1 2; 3 5 2]));
printf("%g %g %g\n", median(A, 2));
printf("%d\n", var([2 4 4 4 5 5 7 9], 1));
disp(A - mean(A));
