% increment and decrement operators as statements
x = 5;
x++;
x
x--;
x
++x;
x
--x;
x
x += 1
x -= 2
v = [1 2 3];
try, eval('v(2)++; v'), catch err, disp(err.message); end
try, eval('v(end)--; v'), catch err, disp(err.message); end
try, eval('y = x++'), catch err, disp(err.message); end
try, eval('y = ++x'), catch err, disp(err.message); end
try, eval('x++, x'), catch err, disp(err.message); end
try, eval('x ++; x'), catch err, disp(err.message); end
try, eval('z = x+++1'), catch err, disp(err.message); end
try, eval('z = x++ +1'), catch err, disp(err.message); end
try, eval('z = x + +1'), catch err, disp(err.message); end
try, eval('z = x - -1'), catch err, disp(err.message); end
try, eval('z = x--1'), catch err, disp(err.message); end
try, eval('z = x++1'), catch err, disp(err.message); end
s.n = 1;
try, eval('s.n++; s.n'), catch err, disp(err.message); end
c = {1};
try, eval('c{1}++; c'), catch err, disp(err.message); end
try, eval('q_undefined++'), catch err, disp(err.message); end
try, eval('5++'), catch err, disp(err.message); end
try, eval('t = true; t++; class(t), t'), catch err, disp(err.message); end
try, eval('k = int8(127); k++; k'), catch err, disp(err.message); end
try, eval('m = ''a''; m++; class(m), m'), catch err, disp(err.message); end
printf("done\n");
