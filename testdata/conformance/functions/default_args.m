1;
% default-argument idioms
function r = scale(x, factor)
  if nargin < 2
    factor = 10;
  end
  r = x * factor;
end
function r = greet(name, punct)
  if !exist("name", "var") || isempty(name)
    name = "world";
  end
  if !exist("punct", "var")
    punct = "!";
  end
  r = ["hello " name punct];
end
printf("%d\n", scale(3));
printf("%d\n", scale(3, 2));
disp(greet());
disp(greet("bob"));
disp(greet([], "?"));
disp(greet("amy", "."));
function r = pad(s, width, ch)
  if nargin < 3, ch = "*"; end
  if nargin < 2, width = 6; end
  r = [repmat(ch, 1, width - length(s)) s];
end
disp(pad("ab"));
disp(pad("ab", 4));
disp(pad("ab", 5, "-"));
