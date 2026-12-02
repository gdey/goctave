% cumsum, cumprod, diff
disp(cumsum(1:5));
disp(cumprod(1:5));
A = [1 2; 3 4];
disp(cumsum(A));
disp(cumsum(A, 2));
disp(cumprod(A));
disp(diff([1 4 9 16]));
disp(diff(A));
disp(diff([1 4 9 16], 2));
disp(cumsum(ones(1, 5)));
disp(diff(A, 1, 2)');
disp(cumsum([1; 2; 3])');
printf("%d\n", prod(1:5));
disp(cumsum([1 -1 1 -1]));
printf("%d %d\n", numel(diff(1:10)), isempty(diff(5)));
printf("%d\n", cumsum(1:6)(6));
x = [3 1 4 1 5];
printf("%d\n", cumsum(x)(end) == sum(x));
