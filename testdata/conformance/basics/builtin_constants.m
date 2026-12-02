% built-in constants and shadowing them with variables
printf("%.4f\n", pi);
printf("%.4f\n", e);
printf("%d %d\n", true, false);
printf("%d\n", imag(i));
printf("%d\n", imag(j));
pi = 3;
printf("%d\n", pi);
clear pi
printf("%.4f\n", pi);
for i = 1:3
end
printf("%d\n", i);
printf("%d\n", imag(2i));
clear i
printf("%d\n", imag(i));
printf("%.4f\n", pi / 2);
printf("%d\n", Inf > 0);
printf("%d\n", isnan(NaN));
printf("%d\n", isna(NA));
printf("%d %d\n", size(pi));
printf("%d %d\n", size(ones(2, 3) * pi));
printf("%d %d\n", size(zeros(2)));
printf("%d %d\n", size(Inf(1, 3)));
