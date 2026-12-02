% integer division with explicit rounding modes
printf("%d\n", idivide(int32(7), int32(2)));
printf("%d\n", idivide(int32(7), int32(2), "ceil"));
printf("%d\n", idivide(int32(7), int32(2), "round"));
printf("%d\n", idivide(int32(7), int32(2), "floor"));
printf("%d\n", idivide(int32(7), int32(2), "fix"));
printf("%d\n", idivide(int32(-7), int32(2)));
printf("%d\n", idivide(int32(-7), int32(2), "floor"));
printf("%d\n", idivide(int32(-7), int32(2), "ceil"));
printf("%d\n", idivide(int32(-7), int32(2), "round"));
disp(class(idivide(int32(7), int32(2))));
r = idivide(int32([10 11 12]), int32(4), "floor");
printf("%d ", r);
printf("\n");
