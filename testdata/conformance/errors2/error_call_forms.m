% forms of the error() call and the resulting message / identifier
try, error('simple message'), catch err, disp(['[' err.message '] [' err.identifier ']']); end
try, error('value %d and %s', 5, 'str'), catch err, disp(['[' err.message '] [' err.identifier ']']); end
try, error('Pkg:id', 'with id %d', 7), catch err, disp(['[' err.message '] [' err.identifier ']']); end
try, error('Pkg:sub:id', 'three part'), catch err, disp(['[' err.message '] [' err.identifier ']']); end
try, error('Only:id'), catch err, disp(['[' err.message '] [' err.identifier ']']); end
try, error('has space: not id'), catch err, disp(['[' err.message '] [' err.identifier ']']); end
try, error('trailing newline\n'), catch err, disp(['[' err.message '] [' err.identifier ']']); end
try, error("dq trailing newline\n"), catch err, disp(['[' err.message '] [' err.identifier ']']); end
try, error('percent %% literal'), catch err, disp(['[' err.message ']']); end
try, error('100% sure'), catch err, disp(['[' err.message ']']); end
try, error('tab\there'), catch err, disp(['[' err.message ']']); end
try, error('Pkg:id', 'tab\there %d', 1), catch err, disp(['[' err.message ']']); end
try, error('%s', 'backslash\n kept'), catch err, disp(['[' err.message ']']); end
try, error('%d items', [1 2 3]), catch err, disp(['[' err.message ']']); end
try, error(''), disp('empty message does not throw'), catch err, disp(['[' err.message ']']); end
try, error('id:x', ''), disp('empty with id'), catch err, disp(['[' err.message '] [' err.identifier ']']); end
try, error(), catch err, disp(['[' err.message ']']); end
try, error(5), catch err, disp(['[' err.message ']']); end
try, error('a:b', 5), catch err, disp(['[' err.message '] [' err.identifier ']']); end
try, error('Octave:some-id', 'octave style id'), catch err, disp(['[' err.message '] [' err.identifier ']']); end
try, error('1:2', 'numeric id?'), catch err, disp(['[' err.message '] [' err.identifier ']']); end
try, error(':x', 'colon first'), catch err, disp(['[' err.message '] [' err.identifier ']']); end
try, error('a:b c', 'd'), catch err, disp(['[' err.message '] [' err.identifier ']']); end
printf("done\n");
