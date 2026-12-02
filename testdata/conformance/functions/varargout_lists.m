1;
% variable-length return lists
function varargout = spread(v)
  for k = 1:nargout
    varargout{k} = v(k);
  end
end
function [first, varargout] = head_rest(varargin)
  first = varargin{1};
  varargout = varargin(2:end);
end
[a, b, c] = spread([7 8 9]);
printf("%d %d %d\n", a, b, c);
[a, b] = spread([1 2 3]);
printf("%d %d\n", a, b);
[h, r1, r2] = head_rest("x", "y", "z");
printf("%s %s %s\n", h, r1, r2);
h = head_rest(42);
printf("%d\n", h);
function varargout = minmax(v)
  varargout{1} = min(v);
  if nargout > 1
    varargout{2} = max(v);
  end
end
lo = minmax([4 2 9]);
[lo2, hi2] = minmax([4 2 9]);
printf("%d %d %d\n", lo, lo2, hi2);
c = cell(1, 3);
[c{:}] = spread([5 6 7]);
printf("%d ", c{:});
printf("\n");
