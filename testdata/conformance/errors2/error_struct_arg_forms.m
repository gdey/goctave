% error() with a struct argument, and fields of the caught object
s.message = 'from struct';
s.identifier = 'My:struct';
try, error(s), catch err, disp(['[' err.message '] [' err.identifier ']']); end
t.message = 'only message';
try, error(t), catch err, disp(['[' err.message '] [' err.identifier ']']); end
u.message = 'msg';
u.identifier = 'A:b';
u.stack = struct('file', {}, 'name', {}, 'line', {}, 'column', {});
try, error(u), catch err, disp(['[' err.message '] [' err.identifier ']']); end
try, error(struct()), disp('empty struct no error'), catch err, disp(['[' err.message ']']); end
try, error(struct('message', '')), disp('empty message no error'), catch err, disp(['[' err.message ']']); end
try, error(struct('identifier', 'A:b')), disp('no message field'), catch err, disp(['[' err.message ']']); end
try
  error('X:y', 'probe');
catch err
  disp(class(err));
  disp(isfield(err, 'message'));
  disp(isstruct(err));
  disp(isobject(err));
  disp(class(err.stack));
  disp(isfield(err.stack, 'line'));
  disp(isfield(err.stack, 'name'));
  disp(isfield(err.stack, 'file'));
  disp(isfield(err.stack, 'column'));
  disp(ischar(err.message));
  disp(ischar(err.identifier));
end
try
  x = [1 2 3](7);
catch err
  disp(class(err));
  disp(err.identifier);
  disp(isempty(err.stack));
end
try, error('A:b', 'x'); catch, disp(lasterr); end
try
  error('A:b', 'second');
catch
  [msg, id] = lasterr();
  disp(['[' msg '] [' id ']']);
end
printf("done\n");
