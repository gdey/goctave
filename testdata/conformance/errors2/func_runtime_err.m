% errors raised inside user functions: message text does not depend on depth
1;
function r = fr_index(v)
  r = v(10);
end
function r = fr_arith(a, b)
  r = a + b;
end
function r = fr_field(s)
  r = s.missing;
end
function r = fr_call(x)
  r = fr_index(x) + 1;
end
function fr_custom(n)
  error('Fr:custom', 'custom failure %d', n);
end
function r = fr_argcheck(a, b)
  r = a * b;
end
try, fr_index([1 2 3]), catch err, disp(err.message); disp(err.identifier); end
try, fr_arith([1 2], [1 2 3]), catch err, disp(err.message); end
try, fr_field(struct('a', 1)), catch err, disp(err.message); end
try, fr_call([1 2]), catch err, disp(err.message); end
try, fr_custom(4), catch err, disp(err.message); disp(err.identifier); end
try, fr_argcheck(1), catch err, disp(err.message); disp(err.identifier); end
try, fr_field(5), catch err, disp(err.message); end
try, fr_index({}), catch err, disp(err.message); end
try, fr_arith('a', {1}), catch err, disp(err.message); end
try, cellfun(@fr_index, {[1 2]}), catch err, disp(err.message); end
try, fr_call(), catch err, disp(err.message); end
try
  fr_custom(9);
catch err
  disp(class(err.stack));
  disp(isfield(err.stack, 'name'));
  disp(numel(err.stack) >= 1);
  if numel(err.stack) >= 1
    disp(class(err.stack(1).name));
    disp(class(err.stack(1).line));
  end
end
printf("done\n");
