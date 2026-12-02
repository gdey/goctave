% Newton's method for a scalar root, with a numerical derivative fallback.
function [x, iters, history] = newton_root(f, x0, tol, maxit)
  if nargin < 3 || isempty(tol)
    tol = 1e-10;
  end
  if nargin < 4, maxit = 50; end
  x = x0;
  history = zeros(1, maxit);
  for iters = 1:maxit
    fx = f(x);
    dfx = central_diff(f, x);
    if abs(dfx) < eps
      warning('newton_root:flat', 'derivative vanished at x = %g', x);
      break;
    end
    step = fx / dfx;
    x -= step;
    history(iters) = x;
    if abs(step) <= tol * max(1, abs(x))
      break
    end
  end
  history = history(1:iters);
end

function d = central_diff(f, x)
  h = sqrt(eps) * max(1, abs(x));
  d = (f(x + h) - f(x - h)) / (2 * h);
end
