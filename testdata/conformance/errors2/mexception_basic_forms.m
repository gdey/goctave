% MException construction, throw and fields
try
  ME = MException('a:b', 'msg %d', 3);
  disp(class(ME));
  disp(ME.message);
  disp(ME.identifier);
  disp(class(ME.stack));
catch err
  disp(err.message);
end
try
  ME = MException('a:b', 'msg %d', 3);
  throw(ME);
catch err
  disp(['[' err.message '] [' err.identifier '] ' class(err)]);
end
try
  error(MException('c:d', 'via error'));
catch err
  disp(['[' err.message '] [' err.identifier ']']);
end
try
  ME = MException('e:f', 'plain');
  rethrow(ME);
catch err
  disp(['[' err.message '] [' err.identifier ']']);
end
try, ME = MException('noid', 'x'); disp(ME.identifier); catch err, disp(err.message); end
try, ME = MException('a:b'); disp(ME.message); catch err, disp(err.message); end
try, ME = MException(); catch err, disp(err.message); end
try, ME = MException('a:b', '%s-%s', 'p', 'q'); disp(ME.message); catch err, disp(err.message); end
try
  error('Some:id', 'caught as object');
catch err
  try
    disp(isa(err, 'MException'));
    e2 = err;
    disp(e2.message);
    throw(err);
  catch err3
    disp(['[' err3.message '] [' err3.identifier ']']);
  end
end
try
  ME = MException('a:b', 'fields');
  ME.message = 'changed';
  disp(ME.message);
catch err
  disp(err.message);
end
printf("done\n");
