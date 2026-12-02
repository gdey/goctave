% converting between subscripts and linear indices
printf("%d\n", sub2ind([3 4], 2, 3));
[r, c] = ind2sub([3 4], 8);
printf("%d %d\n", r, c);
disp(sub2ind([3 4], [1 3], [1 4]));
[r, c] = ind2sub([2 3], 1:6);
disp(r);
disp(c);
A = reshape(1:12, 3, 4);
printf("%d\n", A(sub2ind(size(A), 2, 3)));
printf("%d\n", sub2ind([2 3 4], 2, 3, 4));
[a, b, c] = ind2sub([2 3 4], 10);
printf("%d %d %d\n", a, b, c);
[m, i] = max(A(:));
[r, c] = ind2sub(size(A), i);
printf("%d at (%d,%d)\n", m, r, c);
