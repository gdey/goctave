% string indexing, assignment and growth with padding
s = 'hello';
r1 = s(1)
r2 = s(end:-1:1)
r3 = s([1 1 1])
r4 = s(logical([1 0 1 0 1]))
r5 = s(:)'
r6 = size(s(:))
s(1) = 'J'
s(end+1) = '!'
s(10) = 'x';
double(s)
t = 'abc';
t(2) = []
t(end+1:end+3) = 'xyz'
t([1 end]) = 'QQ'
t(:) = '-'
u = 'abc';
u(2) = 66
class(u)
u(2) = 66.6;
double(u)
v = 'ab';
v(2, :) = 'cd'
v(3, 1) = 'e';
double(v)
size(v)
w = '';
w(3) = 'c';
double(w)
x = 'abc';
x(5:6) = 'yz';
double(x)
y = 'hello world';
y(y == ' ') = '_'
y(y == 'o') = []
z = 'abc';
z(end:-1:1) = z
m = ['ab'; 'cd'];
m(:, 1)'
m(2, :)
m(end, end)
m(:)'
try, z(2) = 'xy', catch err, disp(err.message); end
try, z(1:2) = 'x', catch err, disp(err.message); end
try, z{1}, catch err, disp(err.message); end
try, z(0), catch err, disp(err.message); end
try, z(4), catch err, disp(err.message); end
try, q = 'abc'; q(2) = {1}, catch err, disp(err.message); end
try, q = 'abc'; q(2) = true; class(q), double(q), catch err, disp(err.message); end
try, q = 'abc'; q(2) = int8(66); class(q), catch err, disp(err.message); end
try, q = 'abc'; q.f = 1, catch err, disp(err.message); end
try, length(""), catch err, disp(err.message); end
try, numel(''), catch err, disp(err.message); end
printf("done\n");
