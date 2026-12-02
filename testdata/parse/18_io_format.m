% Output formatting of many kinds.
x = pi;
printf("%d %i %5.2f %e %g %s %c %%\n", 1, 2, x, x, x, "str", 'c');
fprintf('%6.3f\n', [1.5; 2.5; 3.5]);
fprintf(1, 'to stdout: %s\n', 'yes');
fprintf("tab\tseparated\tvalues\n");
disp(sprintf('%08.3f|%-8d|%+d', x, 42, 7));
s = sprintf('%x %o %E %G', 255, 8, 12345.678, 0.00001);
str = num2str(x, 8);
line = repmat('-', 1, 40);
disp(line);
header = sprintf('%-10s%10s%10s', 'name', 'value', 'unit');
rows = {'length', 1.5, 'm'; 'mass', 70, 'kg'; 'time', 9.58, 's'};
for r = 1:size(rows, 1)
  printf('%-10s%10.2f%10s\n', rows{r, :});
end
x
y = x;
z = [1 2 3]
empty = []
name = 'unsuppressed string'
b = true
c = {1, 'two'}
st.field = 1
1 + 1
ans;
display(x);
fdisp(stdout, [1 2; 3 4]);
puts("puts output\n"); fputs(stdout, "fputs output\n");
format long; pi, format short; pi
