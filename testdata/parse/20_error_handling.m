function result = error_handling_demo(input)
  result = struct('ok', false, 'msg', '');
  try
    validate(input);
    result.ok = true;
  catch err
    result.msg = err.message;
    switch err.identifier
      case 'demo:type'
        result.code = 1;
      case {'demo:range', 'demo:size'}
        result.code = 2;
      otherwise
        rethrow(err);
    end
  end
  try
    x = risky(input);
  catch
    x = NaN;
  end
  try, y = 1 / x; catch e, y = 0; disp(e.message); end
  unwind_protect
    state = warning('off', 'all');
    z = cleanup_demo(x, y);
  unwind_protect_cleanup
    warning(state);
  end_unwind_protect
  result.z = z;
end

function validate(v)
  if ~isnumeric(v)
    error('demo:type', 'expected numeric input, got %s', class(v));
  elseif any(v(:) < 0)
    error('demo:range', 'negative values are not allowed');
  elseif numel(v) > 100
    error('demo:size', 'input too large (%d elements)', numel(v));
  end
end

function x = risky(v)
  if isempty(v), error('empty'); end
  x = v(1);
end

function z = cleanup_demo(x, y)
  z = x + y;
  if isnan(z)
    warning('demo:nan', 'result is NaN');
    z = 0;
  end
  ME = MException('demo:made', 'made %d', 1);
  try
    throw(ME);
  catch caught
    z += numel(caught.stack) * 0;
  end
end
