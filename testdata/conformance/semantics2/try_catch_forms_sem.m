% the different syntactic forms of try/catch
try
  error('one');
catch err
  disp(err.message);
end
try, error('two'); catch err, disp(err.message); end
try
  error('three');
catch
  disp(lasterr());
end
try, error('four'); catch, disp('four caught'); end
try
  error('five');
end
disp('try without catch continues');
try
  error('Six:id', 'six');
catch ME
  disp(ME.identifier);
end
try
  x = 1;
catch
  disp('not run');
end
x
try
  try
    error('inner');
  catch e1
    error('outer from %s', e1.message);
  end
catch e2
  disp(e2.message);
end
try
  error('eight');
end_try_catch
try, eval('try error(''nine''); catch disp(''nine caught''); end'), catch err, disp(err.message); end
try, eval('try, error(''nine-b''), catch disp(lasterr()), end'), catch err, disp(err.message); end
try, eval('try, error(''nine-c''); catch err; disp(err.message); end'), catch err, disp(err.message); end
try
  error('Ten:x', 'ten');
catch err
  s = err.stack;
  disp(class(s));
  disp(class(err));
end
e = [];
try
  error('eleven');
catch e
end
disp(e.message);
err = 5;
try
  error('twelve');
catch err
end
class(err)
try
  y = 1;
  error('thirteen');
  y = 2;
catch
end
y
printf("done\n");
