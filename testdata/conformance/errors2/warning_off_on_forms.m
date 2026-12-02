% disabling and re-enabling warnings by id
warning('off', 'My:quiet');
warning('My:quiet', 'should not print');
disp('after disabled warning');
[msg, id] = lastwarn();
disp(['[' msg '] [' id ']']);
warning('on', 'My:quiet');
warning('My:quiet', 'prints again');
s = warning('query', 'My:quiet');
disp(s.identifier);
disp(s.state);
warning('off', 'My:quiet');
s = warning('query', 'My:quiet');
disp(s.state);
warning('on', 'My:quiet');
old = [];
try, old = warning('off', 'all'); catch err, disp(err.message); end
warning('silenced entirely');
warning('Any:id', 'also silenced');
disp(class(old));
try, warning(old); catch err, disp(err.message); end
warning('back on');
warning off My:cmd
warning('My:cmd', 'command syntax off');
warning on My:cmd
warning('My:cmd', 'command syntax on');
printf("done\n");
