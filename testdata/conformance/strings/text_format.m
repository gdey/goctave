% aligned text output with printf
names = {'Ann', 'Bob', 'Christina'};
scores = [93.5 78.25 88];
for k = 1:3
  printf("%-10s|%6.2f|%3d\n", names{k}, scores(k), k);
end
printf("%s\n", repmat('=', 1, 20));
printf("%5s|%-5s|%5s\n", 'ab', 'cd', 'ef');
printf("[%6.2f]\n", pi);
printf("[%-8d]\n", 42);
printf("[%08.3f]\n", pi);
printf("[%+5d]\n", 7);
printf("[% d]\n", 7);
printf("%3d%%\n", 50);
line = sprintf("%d-", 1:5);
line(end) = [];
disp(line);
pad = floor((11 - length('abc')) / 2);
printf("[%s]\n", [blanks(pad) 'abc' blanks(11 - 3 - pad)]);
for k = [1 10 100]
  printf("%4d|%-4d|%04d\n", k, k, k);
end
