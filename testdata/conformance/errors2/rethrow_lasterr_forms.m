% rethrow, lasterr and getReport-free inspection
try
  try
    error('In:ner', 'inner %d', 1);
  catch e1
    rethrow(e1);
  end
catch e2
  disp(['[' e2.message '] [' e2.identifier ']']);
end
try
  try
    x = [1 2](3);
  catch e1
    error('Wrap:id', 'wrapped: %s', e1.message);
  end
catch e2
  disp(['[' e2.message '] [' e2.identifier ']']);
end
try, rethrow(struct('message', 'manual', 'identifier', 'M:n')), catch e3, disp(['[' e3.message '] [' e3.identifier ']']); end
try, rethrow(struct('message', 'manual2', 'identifier', 'M:n', 'stack', struct('file', '', 'name', 'f', 'line', 1, 'column', 2))), catch e3, disp(['[' e3.message '] [' e3.identifier ']']); end
try, rethrow(struct('message', 'no id')), catch e3, disp(['[' e3.message ']']); end
try, rethrow(5), catch e3, disp(['[' e3.message ']']); end
try, rethrow(), catch e3, disp(['[' e3.message ']']); end
try
  error('Last:one', 'remember me');
catch
end
disp(lasterr());
lasterr('set by hand');
disp(lasterr());
try, error(lasterr()), catch e4, disp(['[' e4.message ']']); end
try
  error('Outer:a', 'first');
catch e5
  try
    error('Outer:b', 'second');
  catch e6
    disp(['[' e5.message '] [' e6.message ']']);
  end
  disp(['[' e5.message ']']);
end
printf("done\n");
