% trapz and interp1
printf("%d\n", trapz([1 2 3]));
x = 0:0.5:2;
printf("%.4f\n", trapz(x, x .^ 2));
printf("%g ", cumtrapz([1 2 3])); printf("\n");
xs = [1 2 3];
ys = [10 20 30];
printf("%d\n", interp1(xs, ys, 2.5));
printf("%g ", interp1(xs, ys, [1.5 2 2.75])); printf("\n");
printf("%d\n", isnan(interp1(xs, ys, 4)));
printf("%d\n", interp1(xs, ys, 2.4, 'nearest'));
printf("%d\n", interp1(xs, ys, 4, 'linear', 'extrap'));
printf("%d\n", interp1(xs, ys, 0, 'linear', 0));
t = linspace(0, pi, 101);
printf("%.4f\n", trapz(t, sin(t)));
printf("%d\n", trapz([1 1 1 1]));
disp(trapz([1 2; 3 4]));
printf("%d\n", interp1([0 10], [0 100], 3));
