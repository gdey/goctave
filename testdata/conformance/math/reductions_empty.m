% reductions of empty arrays
printf("%d %d\n", sum([]), prod([]));
printf("%d %d\n", isempty(max([])), isempty(min([])));
printf("%d %d\n", size(max([])));
disp(sum(zeros(0, 3)));
printf("%d %d\n", size(sum(zeros(3, 0))));
disp(prod(zeros(0, 2)));
printf("%d\n", sum(1:0));
printf("%d %d\n", isempty(cumsum([])), isempty(sort([])));
printf("%d\n", numel(find([])));
printf("%d\n", norm([]));
printf("%d %d\n", any([]), all([]));
printf("%d\n", isempty(unique([])));
printf("%d %d\n", size(sum([], 1)));
printf("%d %d\n", size(sum([], 2)));
printf("%d\n", sum(sum([])));
printf("%d\n", isempty(abs([])));
printf("%d\n", isempty([] * 5));
printf("%d\n", sum(zeros(1, 0)));
