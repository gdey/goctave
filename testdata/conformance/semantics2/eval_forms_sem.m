% eval forms: display, catch strings, return values, multiple statements
eval('x = 1')
eval('x = 2;')
eval('x')
eval('x;')
eval('3 + 4')
eval('3 + 4;')
ans
eval('y = 1, z = 2')
eval('y = 3; z = 4')
eval('disp(5)')
eval('bad syntax here', 'disp(''caught'')')
eval('error(''boom'')', 'disp(lasterr())')
eval('undefined_fn_ev(1)', 'disp(''caught undefined'')')
try, v = eval('1 + 1'), catch err, disp(err.message); end
try, v = eval('1 + 1;'), catch err, disp(err.message); end
try, v = eval('q = 5'), catch err, disp(err.message); end
try, v = eval('disp(5)'), catch err, disp(err.message); end
try, [a, b] = eval('deal(1, 2)'), catch err, disp(err.message); end
try, v = eval('bad bad', '42'), catch err, disp(err.message); end
try, v = eval('1', '2'), catch err, disp(err.message); end
eval('for k = 1:3, printf("%d ", k); end, printf("\n");')
eval("m = [1 2\n3 4]")
eval("p = 1;\nq = 2\nr = 3;")
eval('  w = 7  ')
eval('w, w; w')
eval('% just a comment')
eval('')
eval('1;')
eval('s.f = 1')
eval('c = {1, ''a''}')
eval('if true, disp(''in if''), end')
eval('function_free = 1;'); function_free
str = 'k2 = 10;';
eval(str); k2
eval(['k3 = ' num2str(5) ' * 2'])
eval('eval(''nested = 1'')')
eval('x = 1; error(''mid'')', 'x')
try, eval('1 +', 'disp(''incomplete caught'')'), catch err, disp(err.message); end
try, eval('x = '), catch err, disp(err.message); end
try, eval(5), catch err, disp(err.message); end
try, eval(), catch err, disp(err.message); end
eval('ans = 9;'); ans
eval('5;'); ans
printf("done\n");
