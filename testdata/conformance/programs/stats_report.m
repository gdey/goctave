% matrix-based statistics report
scores = [78 85 92; 64 70 58; 90 95 99; 55 61 73];
names = {'Ada', 'Ben', 'Cleo', 'Dan'};
[n, m] = size(scores);
printf("%-6s %5s %5s %5s %7s %s\n", "name", "ex1", "ex2", "ex3", "mean", "grade");
for k = 1:n
  avg = mean(scores(k, :));
  if avg >= 90
    grade = 'A';
  elseif avg >= 75
    grade = 'B';
  elseif avg >= 60
    grade = 'C';
  else
    grade = 'D';
  end
  printf("%-6s %5d %5d %5d %7.2f %s\n", names{k}, scores(k, :), avg, grade);
end
printf("%-6s %5.1f %5.1f %5.1f\n", "mean", mean(scores));
printf("%-6s %5d %5d %5d\n", "max", max(scores));
printf("%-6s %5d %5d %5d\n", "min", min(scores));
[best, idx] = max(mean(scores, 2));
printf("best: %s (%.2f)\n", names{idx}, best);
printf("overall mean: %.3f\n", mean(scores(:)));
printf("std per exam: %.3f %.3f %.3f\n", std(scores));
above = sum(scores(:) > mean(scores(:)));
printf("above average: %d of %d\n", above, numel(scores));
improved = find(scores(:, 3) > scores(:, 1))';
printf("improved: %s\n", strjoin(names(improved), ", "));
