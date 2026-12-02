% lastwarn get/set forms and interaction with lasterr
lastwarn('');
[msg, id] = lastwarn()
warning('Lw:one', 'first');
m1 = lastwarn()
lastwarn('manual');
[msg, id] = lastwarn()
lastwarn('manual2', 'Lw:two');
[msg, id] = lastwarn()
try
  error('Le:one', 'an error');
catch
end
[emsg, eid] = lasterr()
[msg, id] = lastwarn()
warning('off', 'Lw:hidden');
warning('Lw:hidden', 'hidden text');
[msg, id] = lastwarn()
warning('on', 'Lw:hidden');
try, lastwarn(1, 2, 3), catch err, disp(err.message); end
try, lastwarn(5), catch err, disp(err.message); end
printf("done\n");
