1;
% exist() and isempty() on optional arguments
function report(a, b)
  printf("%d %d", exist("a", "var"), exist("b", "var"));
  printf(" %d\n", exist("c", "var"));
end
function r = opt(x)
  if nargin == 0 || isempty(x)
    r = "default";
  else
    r = "given";
  end
end
report();
report(1);
report(1, 2);
disp(opt());
disp(opt([]));
disp(opt(0));
disp(opt(""));
x = 5;
printf("%d %d\n", exist("x", "var"), exist("nope", "var"));
printf("%d\n", exist("x"));
clear x
printf("%d\n", exist("x"));
printf("%d\n", exist("sin") > 0);
printf("%d\n", exist("surely_not_defined_anywhere"));
