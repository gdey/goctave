% trace and rank
printf("%d\n", trace(magic(3)));
printf("%d\n", trace([1 2; 3 4]));
printf("%d\n", rank(magic(4)));
printf("%d\n", rank(eye(3)));
printf("%d\n", rank([1 2; 2 4]));
printf("%d\n", rank(zeros(2)));
printf("%d\n", rank([1 2 3; 4 5 6]));
printf("%d\n", rank([1 0; 0 1; 1 1]));
printf("%d\n", trace(eye(4)));
A = [2 1; 1 3];
printf("%d\n", trace(A * A') == sum(A(:) .^ 2));
printf("%d\n", rank(magic(3)));
printf("%d\n", rank([1 2 3]' * [1 2 3]));
