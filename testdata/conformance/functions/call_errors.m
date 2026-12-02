1;
% calling functions with the wrong number of arguments
function r = one(x)
  r = x;
end
try
  one(1, 2);
catch err
  disp(err.message);
end
try
  [a, b] = one(1);
catch err
  disp(err.message);
end
try
  one();
catch err
  disp(err.message);
end
f = @(x) x + 1;
try
  f(1, 2);
catch err
  disp(err.message);
end
function noret()
end
try
  v = noret();
catch err
  disp("caught");
end
