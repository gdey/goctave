% eye, diag, triu, tril
disp(full(eye(2)));
disp(full(diag([1 2 3])));
A = [1 2 3; 4 5 6; 7 8 9];
disp(diag(A)');
disp(diag(A, 1)');
disp(diag(A, -1)');
disp(full(diag([1 2], 1)));
disp(triu(A));
disp(tril(A));
disp(triu(A, 1));
disp(tril(A, -1));
printf("%d %d\n", size(eye(2, 3)));
printf("%d\n", isequal(triu(A) + tril(A, -1), A));
printf("%d\n", sum(diag(A)) == trace(A));
printf("%d %d\n", size(diag([1 2 3])));
printf("%d %d\n", size(diag(A)));
I = eye(3);
printf("%d %d %d\n", I(1, 1), I(1, 2), isequal(I * A, A));
