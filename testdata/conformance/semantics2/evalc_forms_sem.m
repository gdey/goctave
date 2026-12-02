% evalc captures output of display, disp, printf
s1 = evalc('disp(5)')
s2 = evalc('x = 5')
s3 = evalc('x = 5;')
s4 = evalc('printf("a\nb\n")')
s5 = evalc('y = [1 2; 3 4]')
s6 = evalc('disp(''a''), disp(''b'')')
s7 = evalc('3 + 4')
try, ans, catch err, disp(err.message); end
double(evalc('disp(1)'))
double(evalc('q = 1'))
size(evalc('1;'))
class(evalc('1;'))
try, s8 = evalc('error(''in evalc'')'), catch err, disp(err.message); end
try, s9 = evalc('bad syntax here'), catch err, disp(err.message); end
try, s10 = evalc('undefined_ec'), catch err, disp(err.message); end
s11 = evalc('z = ''str''')
s12 = evalc('c = {1}')
s13 = evalc('t.a = 1')
s14 = evalc('fprintf(''%d\n'', 1:3)')
s15 = evalc('puts("puts\n")')
s16 = evalc('display(5)')
s17 = evalc('w = 1, v = 2')
s18 = evalc('e = []')
s19 = evalc('b = true')
s20 = evalc('i8 = int8(5)')
s21 = evalc('f = @sin')
try, s22 = evalc('evalc(''disp(1)'')'), catch err, disp(err.message); end
try, s23 = evalc('k = evalc(''disp(1)'')'), catch err, disp(err.message); end
try, s24 = evalc('warning(''captured?'')'), catch err, disp(err.message); end
try, [s25, r25] = evalc('7'), catch err, disp(err.message); end
try, s26 = evalc('x', 'disp(''catch'')'), catch err, disp(err.message); end
try, s27 = evalc('error(''e'')', 'disp(''catch ran'')'), catch err, disp(err.message); end
try, s28 = evalc(), catch err, disp(err.message); end
try, s29 = evalc(5), catch err, disp(err.message); end
strtrim(evalc('disp(pi)'))
numel(strsplit(evalc('disp([1;2;3])'), "\n"))
printf("done\n");
