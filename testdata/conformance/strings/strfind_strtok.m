% searching and tokenising
disp(strfind('abcabc', 'bc'));
printf("%d\n", isempty(strfind('abc', 'x')));
disp(strfind('aaa', 'aa'));
r = strfind({'abc', 'bcd'}, 'bc');
printf("%s %d %d\n", class(r), r{1}, r{2});
disp(strfind('hello', 'l'));
printf("%d\n", numel(strfind('mississippi', 'ss')));
printf("%d %d\n", startsWith('hello', 'he'), startsWith('hello', 'lo'));
printf("%d %d\n", endsWith('hello', 'lo'), endsWith('hello', 'he'));
[t, r] = strtok('hello world');
printf("[%s][%s]\n", t, r);
[t, r] = strtok('a,b,c', ',');
printf("[%s][%s]\n", t, r);
printf("[%s]\n", strtok('  lead'));
rest = 'the quick brown fox';
n = 0;
while !isempty(rest)
  [t, rest] = strtok(rest);
  if !isempty(t)
    n++;
    printf("%d:%s ", n, t);
  end
end
printf("\n");
s = 'hello world';
disp(s(strfind(s, 'w'):end));
printf("%d\n", !isempty(strfind(s, 'lo w')));
