% strtok with delimiters, outputs and cell input
[t, r] = strtok('hello world')
[t, r] = strtok('  hello world')
[t, r] = strtok('hello')
[t, r] = strtok('')
[t, r] = strtok('a,b,c', ',')
[t, r] = strtok(',,a,b', ',')
[t, r] = strtok('a;b,c', ',;')
[t, r] = strtok('   ')
t = strtok('one two')
[t, r] = strtok({'a b', 'c d e'})
try, [t, r] = strtok('abc', ''), catch err, disp(err.message); end
try, [t, r] = strtok('abc', 'abc'), catch err, disp(err.message); end
try, [t, r] = strtok("a\tb"), catch err, disp(err.message); end
try, [t, r] = strtok("a\nb"), catch err, disp(err.message); end
try, [t, r] = strtok('a b', 'x'), catch err, disp(err.message); end
try, [t, r] = strtok(5), catch err, disp(err.message); end
try, [t, r] = strtok('a,b', {','}), catch err, disp(err.message); end
try, [t, r] = strtok({'a,b'}, ','), catch err, disp(err.message); end
try, [t, r] = strtok(['ab'; 'cd']), catch err, disp(err.message); end
try, size(strtok('')), catch err, disp(err.message); end
try, [t, r] = strtok('x=1', '='), catch err, disp(err.message); end
try, [t, r] = strtok([65 32 66]), catch err, disp(err.message); end
try, class(strtok({'a b'})), catch err, disp(err.message); end
try, [t, r] = strtok({}), catch err, disp(err.message); end
try, [t, r] = strtok('a b', ' ', 3), catch err, disp(err.message); end
printf("done\n");
