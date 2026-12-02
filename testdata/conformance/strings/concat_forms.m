% string concatenation
s1 = 'foo';
s2 = "bar";
disp([s1, s2]);
disp([s1 ' ' s2]);
disp(strcat('a', 'b', 'c'));
x = strcat('a ', 'b');
printf("[%s]\n", x);
y = strcat({'a '}, 'b');
printf("[%s]\n", y{1});
z = cstrcat('a ', 'b');
printf("[%s]\n", z);
w = ['a ', 'b'];
printf("[%s]\n", w);
printf("%d %d\n", size(['abc'; 'def']));
disp([s1 65]);
c = strcat('x', {'a', 'b'});
printf("%s %s\n", c{:});
disp(class(c));
disp([s1; s2]);
n = 5;
disp(['n = ' num2str(n)]);
disp(['[' repmat('ab', 1, 2) ']']);
t = '';
for k = 1:3
  t = [t sprintf('%d,', k)];
end
disp(t);
disp(length([s1 s2 s1]));
