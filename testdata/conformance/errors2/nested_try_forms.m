% nested try/catch and errors raised inside catch blocks
1;
function nt_thrower(n)
  if n > 0
    nt_thrower(n - 1);
  else
    error('Deep:err', 'bottom reached');
  end
end
try
  try
    error('first');
  catch
    disp('inner caught');
    error('second');
  end
catch err
  disp(err.message);
end
try
  nt_thrower(3);
catch err
  disp(['[' err.message '] [' err.identifier ']']);
end
try
  try
    nt_thrower(1);
  catch inner
    disp(['inner: ' inner.message]);
  end
  disp('after inner');
  error('Outer:x', 'outer');
catch outer
  disp(['outer: ' outer.message]);
end
for k = 1:3
  try
    if k == 2, error('K:two', 'k is %d', k); end
    printf("ok %d\n", k);
  catch err
    printf("caught %s\n", err.message);
    continue;
  end
  printf("end %d\n", k);
end
try
  try
    x = undefined_thing_nt;
  catch
  end
  disp('swallowed');
catch
  disp('not reached');
end
try
  unwind_protect
    error('in body');
  unwind_protect_cleanup
    disp('cleanup');
  end_unwind_protect
catch err
  disp(err.message);
end
printf("done\n");
