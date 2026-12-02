% mean, median and sum along dimensions
A = [1 2 3; 4 5 6];
disp(mean(A, 1));
disp(mean(A, 2)');
printf("%g %g\n", mean(A(:)), mean(mean(A)));
printf("%g %g\n", mean([1 2 3 4]), mean([1; 2; 3]));
B = reshape(1:8, 2, 2, 2);
disp(mean(B, 3));
printf("%d %d %d\n", size(mean(B)));
disp(median(A, 2)');
disp(sum(B, 3));
printf("%g\n", mean([true false true true]));
printf("%d %d\n", size(mean(A)));
printf("%d %d\n", size(mean(A, 2)));
printf("%g\n", mean(A')(1));
