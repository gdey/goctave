% any and all
printf("%d %d\n", any([0 0 1]), all([1 1 0]));
printf("%d %d\n", any([]), all([]));
A = [1 0; 1 1];
disp(any(A));
disp(all(A));
disp(all(A, 2)');
disp(any(A, 2)');
printf("%d %d\n", all(all(A)), any(any(A)));
printf("%d\n", all(A(:) >= 0));
disp(any([0 0; 0 0]));
printf("%d\n", any('abc' == 'b'));
disp(class(any([1 2 3])));
printf("%d\n", all([1 2 3] > 0));
printf("%d\n", any(zeros(1, 0)));
printf("%d\n", all([0.5 -1 Inf]));
x = [3 8 1];
if any(x > 5) && !all(x > 5)
  disp("some but not all");
end
