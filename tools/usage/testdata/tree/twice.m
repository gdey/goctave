function y = twice(x)
  y = helper(x) + localsub(x);
  n = nargin;
  if nargin > 1, frobnicate(n); end
end
function r = localsub(v)
  r = v + size(v, 1);
end
