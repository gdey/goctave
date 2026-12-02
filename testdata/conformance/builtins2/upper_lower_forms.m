% upper, lower, toupper, tolower on strings, cells and non-strings
a = upper('Hello World')
b = lower('Hello World')
c = toupper('abc123')
d = tolower('ABC123')
f = upper({'ab', 'Cd'})
g = lower({'AB'; 'Cd'})
h = upper('')
k = upper(['ab'; 'cd'])
m = upper('a_b-c.d')
try, n = upper(5), catch err, disp(err.message); end
try, p = lower([65 66]), catch err, disp(err.message); end
try, q = upper({1, 'a'}), catch err, disp(err.message); end
try, r = upper({'a', {'b'}}), catch err, disp(err.message); end
try, s = upper(true), catch err, disp(err.message); end
try, t = class(upper(5)), catch err, disp(err.message); end
try, u = upper("dq"), catch err, disp(err.message); end
try, v = upper('aB', 'x'), catch err, disp(err.message); end
try, w = lower(), catch err, disp(err.message); end
try, x = upper(struct('a', 'b')), catch err, disp(err.message); end
try, y = lower({}), catch err, disp(err.message); end
try, z = upper('straBe'), catch err, disp(err.message); end
try, double(upper(char(224))), catch err, disp(err.message); end
printf("done\n");
