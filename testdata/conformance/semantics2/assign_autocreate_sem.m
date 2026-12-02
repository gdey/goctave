% auto-creation through nested indexed assignment
x(2).y(3) = 5
x(1)
x(2).y
c{3}.f = 1
class(c{1})
s.a.b.c = 1
s.a.b.d(2, 2) = 7
q(3) = 1
r(2, 3) = 1
t{2, 2} = 'x'
u.list{3} = 'c'
v(2).name = 'q';
v(end+1).name = 'r';
size(v)
v(1)
{v.name}
w.m(2).n{2} = 5;
w.m(2)
class(w.m(1).n)
z = [];
z(3) = 1
z2 = [];
try, z2.f = 1, catch err, disp(err.message); end
try, k = 5; k.f = 1, catch err, disp(err.message); end
try, k2 = 5; k2{2} = 1, catch err, disp(err.message); end
try, k3 = {}; k3(2).f = 1, catch err, disp(err.message); end
try, k4 = 'abc'; k4(2).f = 1, catch err, disp(err.message); end
printf("done\n");
