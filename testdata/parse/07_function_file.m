function varargout = stats_summary(data, varargin)
  % STATS_SUMMARY  Mean, spread and extremes of a vector.
  %   [m, s, lo, hi] = stats_summary(data, 'trim', 0.1)
  opts = parse_options(varargin{:});
  data = data(:);
  if opts.trim > 0
    data = trim_tails(data, opts.trim);
  end
  m = mean(data);
  s = spread(data, m);
  results = {m, s, min(data), max(data)};
  if nargout == 0
    printf('mean %g, std %g\n', m, s);
    return;
  end
  varargout = results(1:max(nargout, 1));
endfunction

function opts = parse_options(varargin)
  opts = struct('trim', 0, 'verbose', false);
  if mod(numel(varargin), 2) ~= 0
    error('stats_summary:args', 'options must be name/value pairs');
  end
  for i = 1:2:numel(varargin)
    name = lower(varargin{i});
    if ~isfield(opts, name)
      error('unknown option "%s"', name);
    end
    opts.(name) = varargin{i+1};
  end
endfunction

function data = trim_tails(data, frac)
  data = sort(data);
  n = numel(data);
  k = floor(n * frac);
  data = data(k+1:n-k);
endfunction

function s = spread(data, m)
  persistent calls = 0;
  global STATS_DEBUG
  calls++;
  if ~isempty(STATS_DEBUG) && STATS_DEBUG
    printf('spread call %d\n', calls);
  end
  s = sqrt(sum((data - m).^2) / max(numel(data) - 1, 1));
endfunction
