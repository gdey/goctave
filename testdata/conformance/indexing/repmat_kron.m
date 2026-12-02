% repmat and kron
disp(repmat([1 2], 2, 2));
disp(repmat('ab', 1, 3));
disp(repmat(7, 2, 3));
disp(repmat([1; 2], 1, 3));
printf("%d %d\n", size(repmat(1:3, 3, 1)));
disp(kron([1 2], [1 1]));
disp(kron([1 0; 0 1], [1 2; 3 4]));
disp(kron([1 2; 3 4], [1 1]));
c = repmat({'x'}, 1, 3);
printf("%d %s\n", numel(c), c{3});
disp(repmat('-', 1, 10));
printf("%d %d\n", size(repmat([1 2; 3 4], 2)));
disp(repmat('ab', 2, 1));
