1;
% if / elseif / else chains
function r = classify(x)
  if x < 0
    r = "negative";
  elseif x == 0
    r = "zero";
  elseif x < 10
    r = "small";
  else
    r = "large";
  end
end
vals = [-5 0 3 10 99];
for v = vals
  printf("%d: %s\n", v, classify(v));
end
x = 7;
if x > 5
  disp("gt5");
end
if x > 10
  disp("gt10");
else
  disp("le10");
end
if x > 5 && mod(x, 2) == 1
  disp("odd and gt5");
end
if x == 1
elseif x == 7
  disp("seven");
end
if !(x == 7)
  disp("not seven");
else
  disp("is seven");
end
