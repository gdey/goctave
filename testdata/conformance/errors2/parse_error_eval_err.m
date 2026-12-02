% parse errors are catchable when they occur inside eval
try, eval('x = [1 2'), catch err, disp(class(err.message)); disp(err.identifier); end
try, eval('x = (1 + '), catch err, disp(strtok(err.message, "\n")); end
try, eval('x = 1 +* 2'), catch err, disp(strtok(err.message, "\n")); end
try, eval('if true'), catch err, disp(strtok(err.message, "\n")); end
try, eval('end'), catch err, disp(strtok(err.message, "\n")); end
try, eval('x = ''unterminated'), catch err, disp(strtok(err.message, "\n")); end
try, eval('x = {1, 2'), catch err, disp(strtok(err.message, "\n")); end
try, eval('1 = x'), catch err, disp(strtok(err.message, "\n")); end
try, eval('x = 1 2'), catch err, disp(strtok(err.message, "\n")); end
try, eval('function'), catch err, disp(strtok(err.message, "\n")); end
try, eval('x = @'), catch err, disp(strtok(err.message, "\n")); end
try, eval('[a, b] = '), catch err, disp(strtok(err.message, "\n")); end
try, eval('x = 5 5'), catch err, disp(strtok(err.message, "\n")); end
try, eval('x = )'), catch err, disp(strtok(err.message, "\n")); end
try, eval('for'), catch err, disp(strtok(err.message, "\n")); end
eval('x = [1 2', 'disp(''fallback ran'')');
z = 0;
eval('y = 1 +', 'z = 99;');
z
try, eval('x = 3;;; y = 4;'); printf("%d %d\n", x, y); catch err, disp(strtok(err.message, "\n")); end
try, eval(''); disp('empty eval ok'), catch err, disp(err.message); end
try, eval('   '); disp('blank eval ok'), catch err, disp(err.message); end
try, eval('% only a comment'); disp('comment eval ok'), catch err, disp(err.message); end
try, eval(5), catch err, disp(err.message); end
try, eval({'x = 1'}), catch err, disp(err.message); end
printf("done\n");
