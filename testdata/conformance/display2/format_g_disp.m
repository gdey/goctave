% format short g and format long g
format short g
a = pi
b = [pi 1e5 1e-5]
c = 100000.5
d = [1 2; 3 4] / 3
f = 1e10
g = [1e10 1]
format long g
a = pi
b = [pi 1e5 1e-5]
c = 100000.5
d = 1/3
format short
a
printf("done\n");
