% type predicates over a list of sample values
vals = {1, 'a', {1}, struct('a', 1), true, int8(1), single(1), 1 + 2i, @sin, [], '', {}, 1:3, NaN};
names = {'isnumeric', 'ischar', 'iscell', 'isstruct', 'islogical', 'isreal', 'isfloat', 'isinteger', 'isempty', 'is_function_handle', 'iscellstr', 'iscomplex', 'isa_double', 'isbool'};
for k = 1:numel(names)
  nm = names{k};
  try
    if strcmp(nm, 'isa_double')
      r = cellfun(@(v) isa(v, 'double'), vals);
    else
      r = cellfun(@(v) feval(nm, v), vals);
    end
    printf("%-20s %s\n", nm, sprintf('%d', r));
  catch err
    printf("%-20s error: %s\n", nm, err.message);
  end
end
try, isa(1, 'numeric'), catch err, disp(err.message); end
try, isa(1, 'float'), catch err, disp(err.message); end
try, isa(int8(1), 'integer'), catch err, disp(err.message); end
try, isa(int8(1), 'numeric'), catch err, disp(err.message); end
try, isa(single(1), 'float'), catch err, disp(err.message); end
try, isa(true, 'numeric'), catch err, disp(err.message); end
try, isa('a', 'char'), catch err, disp(err.message); end
try, isa(1, {'char', 'double'}), catch err, disp(err.message); end
try, isa(@sin, 'function_handle'), catch err, disp(err.message); end
try, isa({}, 'cell'), catch err, disp(err.message); end
try, isa(struct(), 'struct'), catch err, disp(err.message); end
try, isa(1, 'int8'), catch err, disp(err.message); end
try, isa(1), catch err, disp(err.message); end
try, isa(1, 5), catch err, disp(err.message); end
try, class(1:3), catch err, disp(err.message); end
try, class([]), catch err, disp(err.message); end
try, class(''), catch err, disp(err.message); end
try, class({}), catch err, disp(err.message); end
try, class(@sin), catch err, disp(err.message); end
try, class(struct()), catch err, disp(err.message); end
try, class(1 == 1), catch err, disp(err.message); end
try, class(1i), catch err, disp(err.message); end
try, class(single(1i)), catch err, disp(err.message); end
try, class(int8(1):int8(3)), catch err, disp(err.message); end
try, iscellstr({'a', 'b'}), catch err, disp(err.message); end
try, iscellstr({'a', 1}), catch err, disp(err.message); end
try, iscellstr({}), catch err, disp(err.message); end
try, iscellstr('a'), catch err, disp(err.message); end
try, iscellstr({{'a'}}), catch err, disp(err.message); end
try, isnumeric(true), catch err, disp(err.message); end
try, isnumeric('a'), catch err, disp(err.message); end
try, isreal('a'), catch err, disp(err.message); end
try, isreal(true), catch err, disp(err.message); end
try, isreal({1}), catch err, disp(err.message); end
try, isfloat(int8(1)), catch err, disp(err.message); end
try, ischar({'a'}), catch err, disp(err.message); end
try, isobject(1), catch err, disp(err.message); end
try, isdigit('a1'), catch err, disp(err.message); end
printf("done\n");
