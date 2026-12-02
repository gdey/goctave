1;
% switch on numbers
function r = name_of(n)
  switch n
    case 1
      r = "one";
    case 2
      r = "two";
    case {3, 4, 5}
      r = "few";
    otherwise
      r = "many";
  end
end
for n = [1 2 3 5 6]
  printf("%d %s\n", n, name_of(n));
end
x = 2;
switch x
  case 2
    disp("first match");
  case 2
    disp("second match");
end
switch x * 2
  case 3
    disp("three");
  case 4
    disp("four");
end
switch 9
  case 1
    disp("one");
end
disp("done");
