1;
% switch on strings and cell cases
function r = kind(s)
  switch s
    case "apple"
      r = "fruit";
    case {"carrot", "leek"}
      r = "vegetable";
    case ""
      r = "empty";
    otherwise
      r = "unknown";
  end
end
words = {"apple", "leek", "carrot", "stone", "Apple", "app"};
for k = 1:numel(words)
  printf("%s -> %s\n", words{k}, kind(words{k}));
end
cmd = "stop";
switch lower("STOP")
  case cmd
    disp("matched variable case");
end
switch 'x'
  case 'y'
    disp("y");
  case 'x'
    disp("x");
end
