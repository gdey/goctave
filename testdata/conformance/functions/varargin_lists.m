1;
% variable-length argument lists
function r = count_args(varargin)
  r = numel(varargin);
end
function r = total(varargin)
  r = 0;
  for k = 1:nargin
    r += varargin{k};
  end
end
function show(prefix, varargin)
  printf("%s:", prefix);
  for k = 1:numel(varargin)
    printf(" %s", class(varargin{k}));
  end
  printf(" (nargin=%d)\n", nargin);
end
function r = forward(varargin)
  r = total(varargin{:});
end
printf("%d\n", count_args());
printf("%d\n", count_args(1, "two", [3 4]));
printf("%d\n", total(1, 2, 3, 4));
show("none");
show("mix", 1, "s", {}, true);
printf("%d\n", forward(10, 20, 30));
args = {1, 2, 3};
printf("%d\n", total(args{:}));
printf("%d\n", total(args{2:3}, 100));
printf("%d\n", count_args(args));
printf("%d\n", count_args(args{:}, args{:}));
function r = first_or(default, varargin)
  if isempty(varargin)
    r = default;
  else
    r = varargin{1};
  end
end
printf("%d %d\n", first_or(7), first_or(7, 8));
