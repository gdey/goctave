% reductions on a vector
x = [2 4 4 4 5 5 7 9];
printf("%d %d\n", sum(x), prod(x));
printf("%d %d\n", max(x), min(x));
printf("%g %g %g\n", mean(x), median(x), mode(x));
printf("%.4f %.4f\n", std(x), var(x));
printf("%.4f %.4f\n", std(x, 1), var(x, 1));
printf("%d\n", max(x) - min(x));
printf("%d\n", sum(x .^ 2));
printf("%g\n", sum(x) / numel(x));
printf("%g %g\n", median([3 1 2]), median([4 1 3 2]));
printf("%d\n", mode([1 2 2 3 3]));
printf("%d %d\n", var(5), std([1 1 1]));
printf("%g\n", mean([1 2; 3 4](:)));
printf("%g %g\n", mean(x'), sum(x'));
printf("%d\n", cumsum(x)(end));
printf("%.4f\n", sqrt(sum((x - mean(x)) .^ 2) / (numel(x) - 1)));
