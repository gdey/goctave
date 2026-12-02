1;
% nargin and nargout reflect the call site
function r = count_in(a, b, c)
  r = nargin;
end
function varargout = count_out()
  printf("nargout=%d\n", nargout);
  for k = 1:nargout
    varargout{k} = k * 10;
  end
end
printf("%d\n", count_in());
printf("%d\n", count_in(1));
printf("%d\n", count_in(1, 2));
printf("%d\n", count_in(1, 2, 3));
count_out();
x = count_out();
[x, y] = count_out();
[x, y, z] = count_out();
printf("%d %d %d\n", x, y, z);
function [a, b] = maybe_two()
  a = 1;
  if nargout > 1
    disp("computing b");
    b = 2;
  end
end
p = maybe_two();
[p, q] = maybe_two();
printf("%d %d\n", p, q);
