% mod takes the sign of the divisor, rem the sign of the dividend
printf("%d %d %d %d\n", mod(5, 3), mod(-5, 3), mod(5, -3), mod(-5, -3));
printf("%d %d %d %d\n", rem(5, 3), rem(-5, 3), rem(5, -3), rem(-5, -3));
printf("%g\n", mod(5.5, 2));
printf("%g\n", rem(-5.5, 2));
printf("%d\n", mod(5, 0));
printf("%d\n", mod(-1, 3));
printf("%d\n", mod(3, 3));
printf("%d\n", mod(10, 2.5));
printf("%g\n", mod(-0.5, 1));
printf("%d ", mod([1 2 3 4 5], 2));
printf("\n");
printf("%d ", mod(-2:4, 3));
printf("\n");
printf("%d ", rem(-2:2, 3));
printf("\n");
printf("%d\n", mod(int8(10), int8(3)));
disp(class(mod(int8(10), int8(3))));
printf("%d\n", mod(17, 5) == rem(17, 5));
