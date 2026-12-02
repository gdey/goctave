function y = helper(x)
  persistent count
  global shared
  try
    y = x + count + shared;
  catch err
    disp(err.message);
    y = zeros(size(x));
  end
end
