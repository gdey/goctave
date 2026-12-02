% evalc captures printed output
s = evalc("disp(5)");
printf("%d ", double(s));
printf("\n");
s = evalc("x = 3");
printf("[%s]\n", strtrim(s));
printf("%d\n", x);
s = evalc("printf('a-%d', 7)");
printf("[%s]\n", s);
s = evalc("y = 4;");
printf("%d %d\n", isempty(s), y);
s = evalc("disp('one'); disp('two')");
parts = strsplit(strtrim(s), "\n");
printf("%d %s %s\n", numel(parts), parts{1}, parts{2});
