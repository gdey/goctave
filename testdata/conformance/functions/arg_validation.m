1;
% validating arguments with error()
function r = safe_sqrt(x)
  if !isnumeric(x)
    error("safe_sqrt: X must be numeric");
  elseif x < 0
    error("Demo:negative", "safe_sqrt: negative input %d", x);
  end
  r = sqrt(x);
end
function r = need_two(a, b)
  if nargin != 2
    error("need_two: expected 2 arguments, got %d", nargin);
  end
  r = a + b;
end
printf("%d\n", safe_sqrt(16));
try
  safe_sqrt("abc");
catch err
  disp(err.message);
end
try
  safe_sqrt(-4);
catch err
  disp(err.message);
  disp(err.identifier);
end
try
  need_two(1);
catch err
  disp(err.message);
end
printf("%d\n", need_two(1, 2));
