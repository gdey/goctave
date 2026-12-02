% Global and persistent state.
global counter verbose
global limit = 10
counter = 0;
verbose = false;

function bump(by)
  global counter
  global limit
  if nargin < 1, by = 1; end
  counter = min(counter + by, limit);
end

function n = next_id()
  persistent id;
  if isempty(id)
    id = 0;
  end
  id++;
  n = id;
end

function r = cached_square(x)
  persistent cache_keys = [] cache_vals = [];
  k = find(cache_keys == x, 1);
  if isempty(k)
    cache_keys(end+1) = x;
    cache_vals(end+1) = x^2;
    k = numel(cache_keys);
  end
  r = cache_vals(k);
end

bump(); bump(3); bump(100);
ids = [next_id(), next_id(), next_id()];
vals = arrayfun(@cached_square, [2 3 2 3 4]);
if verbose, printf('%d\n', counter); end
clear -global counter
who
