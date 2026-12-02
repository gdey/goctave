1;
% reverse Polish notation calculator using a stack
function result = rpn(expr)
  stack = [];
  tokens = strsplit(strtrim(expr), " ");
  for k = 1:numel(tokens)
    tok = tokens{k};
    switch tok
      case {"+", "-", "*", "/", "^"}
        if numel(stack) < 2
          error("RPN:underflow", "stack underflow at '%s'", tok);
        end
        b = stack(end);
        a = stack(end - 1);
        stack(end - 1:end) = [];
        switch tok
          case "+"
            stack(end + 1) = a + b;
          case "-"
            stack(end + 1) = a - b;
          case "*"
            stack(end + 1) = a * b;
          case "/"
            stack(end + 1) = a / b;
          case "^"
            stack(end + 1) = a ^ b;
        end
      otherwise
        v = str2double(tok);
        if isnan(v)
          error("RPN:token", "bad token '%s'", tok);
        end
        stack(end + 1) = v;
    end
  end
  if numel(stack) != 1
    error("RPN:leftover", "%d values left on stack", numel(stack));
  end
  result = stack;
end
exprs = {"3 4 +", "5 1 2 + 4 * + 3 -", "2 3 ^ 4 /", "10 2 8 * + 3 -", "1 +", "1 2", "2 x *"};
for k = 1:numel(exprs)
  try
    printf("%-20s = %g\n", exprs{k}, rpn(exprs{k}));
  catch err
    printf("%-20s ! %s (%s)\n", exprs{k}, err.message, err.identifier);
  end
end
