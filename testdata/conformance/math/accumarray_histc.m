% accumarray, histc, nnz
disp(accumarray([1; 2; 1; 3], [10; 20; 30; 40])');
disp(accumarray([1 2 2 3 3 3]', 1)');
disp(histc([1 2 2 3 5], 1:5));
disp(histc([1 2 2 3 5], [0 2 4 6]));
printf("%d\n", nnz([1 0 2 0]));
disp(accumarray([1; 3], [5; 6])');
disp(accumarray([1; 1; 2], [3; 9; 4], [], @max)');
disp(accumarray([1 1; 2 2; 1 1], [1 2 3]));
disp(histc(6, [0 2 4 6]));
printf("%d\n", nnz([1 2; 0 4] > 1));
