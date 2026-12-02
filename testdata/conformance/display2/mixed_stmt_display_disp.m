% display from indexed, op-assign and field assignments
x = [1 2 3];
x(2) = 20
x(5) = 5
x += 1
x(2) = []
c = {};
c{2} = 'a'
c(1) = []
s = struct();
s.a = 1
s.b.c = 2
s.a += 1
m = zeros(2);
m(1, :) = [1 2]
m(:, 1) = []
t = 'abc';
t(2) = 'X'
t(5) = 'Z';
double(t)
printf("done\n");
