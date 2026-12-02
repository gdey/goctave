% a cell array used as a small table
people = {'Ann', 31, 'Oslo'; 'Bob', 25, 'Rome'; 'Cy', 40, 'Lima'};
for r = 1:rows(people)
  printf("%-4s %3d %s\n", people{r, :});
end
ages = [people{:, 2}];
printf("%d %.1f\n", max(ages), mean(ages));
[~, order] = sort(ages);
sorted = people(order, :);
printf("%s ", sorted{:, 1});
printf("\n");
older = people(ages > 30, 1);
printf("%s ", older{:});
printf("\n");
people(end + 1, :) = {'Di', 22, 'Bern'};
printf("%d\n", rows(people));
names = people(:, 1)';
disp(strjoin(names, ','));
lens = cellfun(@numel, people(:, 3));
disp(lens');
