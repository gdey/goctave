% format long for scalars, then back to short
format long
a = pi
b = 1/3
c = 2.5
d = 5
f = 100000.5
g = 1e-5
h = 1e10
k = 123456789.123
m = -pi
n = 0.1
p = 1e15 + 0.5
q = NaN
r = Inf
format short
a
k
printf("done\n");
