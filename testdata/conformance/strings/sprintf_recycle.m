% the template is reused until the arguments are consumed
disp(sprintf("%d,", [1 2 3]));
disp(sprintf("%d-%d;", 1, 2, 3, 4));
disp(sprintf("%s=%d;", "a", 1, "b", 2));
printf("%d\n", isempty(sprintf("%d", [])));
disp(sprintf("%s", [72 105]));
disp(sprintf("%d", "ab"));
printf("%s", sprintf("%d %d\n", [1 2; 3 4]));
disp(sprintf("%s", "abc", "def"));
disp(sprintf("%5s|", "ab", "cde"));
disp(sprintf("%d: %s", 1, "one"));
disp(sprintf("[%s]", ""));
disp(sprintf("%d %d %d|", 1:6));
disp(sprintf("%.1f ", [0.5 1.5; 2.5 3.5]));
x = sprintf("%d", 1:5);
printf("%s %d\n", x, length(x));
disp(sprintf("(%d,%d) ", [1 2; 3 4]'));
c = {"k1", 10, "k2", 20};
disp(sprintf("%s:%d ", c{:}));
