% for and switch over unusual subjects
s = struct('a', {1, 2});
try
  for k = s, disp(class(k)); disp(size(k)); end
catch err
  disp(err.message);
end
t.a = 1; t.b = 'x';
try
  for k = t, disp(class(k)); disp(size(k)); end
catch err
  disp(err.message);
end
try
  for k = @sin, disp(class(k)); end
catch err
  disp(err.message);
end
try
  for k = {1, 'a'}, disp(class(k)); disp(size(k)); end
catch err
  disp(err.message);
end
try
  switch {1}
    case 1, disp('one');
    otherwise, disp('other');
  end
catch err
  disp(err.message);
end
try
  switch struct('a', 1)
    case 1, disp('one');
    otherwise, disp('other');
  end
catch err
  disp(err.message);
end
try
  switch [1 2]
    case 1, disp('one');
    case [1 2], disp('vec');
    otherwise, disp('other');
  end
catch err
  disp(err.message);
end
try
  switch 'a'
    case 97, disp('num');
    case 'a', disp('chr');
  end
catch err
  disp(err.message);
end
try
  switch 1
    case struct('a', 1), disp('struct case');
    otherwise, disp('other');
  end
catch err
  disp(err.message);
end
try
  switch []
    case [], disp('empty matches');
    otherwise, disp('other');
  end
catch err
  disp(err.message);
end
try
  switch @sin
    case 1, disp('one');
    otherwise, disp('other');
  end
catch err
  disp(err.message);
end
printf("done\n");
