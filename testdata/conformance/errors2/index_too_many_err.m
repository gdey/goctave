% too many subscripts and odd subscript counts
x = [1 2 3];
try, x(1, 1, 1), catch err, disp(err.message); end
try, x(1, 1, 2), catch err, disp(err.message); end
try, x(1, 2, 1, 1), catch err, disp(err.message); end
try, x(1, 1, 1, 2), catch err, disp(err.message); end
try, x(), catch err, disp(err.message); end
f = @(a) a;
try, f(1, 2), catch err, disp(err.message); end
try, f(1)(2), catch err, disp(err.message); end
try, f{1}, catch err, disp(err.message); end
try, f.a, catch err, disp(err.message); end
c = {1, 2};
try, c{1, 1, 2}, catch err, disp(err.message); end
try, eval('c{}'), catch err, disp(err.message); end
s.a = 1;
try, s(1, 2), catch err, disp(err.message); end
try, s(1, 1, 1).a, catch err, disp(err.message); end
n = 5;
try, n{1}, catch err, disp(err.message); end
try, n(1)(1)(2), catch err, disp(err.message); end
printf("done\n");
