% eval with code strings
eval("x = 5;");
printf("%d\n", x);
eval("y = x * 2;");
printf("%d\n", y);
eval("3 + 4");
eval("q = 9");
z = eval("5 * 5");
printf("%d\n", z);
eval("1 +", "disp('parse error caught')");
eval("error('boom')", "disp('runtime error caught')");
for k = 1:3
  eval(sprintf("v%d = %d;", k, k * k));
end
printf("%d %d %d\n", v1, v2, v3);
code = "printf('%d\\n', 6 * 7);";
eval(code);
try
  eval("undefined_name_xyz + 1;");
catch err
  disp(err.message);
end
eval("a = 1; b = 2;");
printf("%d\n", a + b);
