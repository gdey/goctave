% warning() called at the top level of a script
warning('simple warning');
warning('value %d and %s', 5, 'str');
warning('my:id', 'text %d', 5);
[msg, id] = lastwarn()
warning('trailing newline\n');
warning("dq trailing newline\n");
warning('My:other', 'another one');
[msg, id] = lastwarn();
disp(['[' msg '] [' id ']']);
warning('percent %% literal');
warning('100% sure');
warning('%s', 'via format');
lastwarn('set by hand', 'By:hand');
[msg, id] = lastwarn();
disp(['[' msg '] [' id ']']);
try, warning(5), catch err, disp(err.message); end
try, warning('Only:idlike'); catch err, disp(err.message); end
x = 1
printf("done\n");
