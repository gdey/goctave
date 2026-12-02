% linspace, logspace and non-integer ranges
a = linspace(0, 1, 11);
printf("%d %d %d\n", numel(a), a(1) == 0, a(end) == 1);
printf("%.1f\n", a(4));
printf("%d\n", all(abs(diff(a) - 0.1) < 1e-12));
printf("%g ", logspace(0, 3, 4)); printf("\n");
printf("%d\n", numel(logspace(0, 1)));
printf("%.4f ", logspace(1, 2, 3)); printf("\n");
r = 0:0.1:1;
printf("%d\n", numel(r));
printf("%g ", linspace(1, 2, 3)); printf("\n");
printf("%g ", linspace(10, 0, 5)); printf("\n");
printf("%d %d\n", numel(1:-0.25:0), numel(0:0.3:1));
printf("%d %d\n", size(linspace(0, 1, 3)'));
printf("%.4f\n", mean(linspace(0, 10, 101)));
printf("%.2f ", 0:0.25:1); printf("\n");
