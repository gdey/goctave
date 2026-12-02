% negative zero, tiny values and columns with mixed tiny/large entries
a = -0
b = 0 * -1
c = [0 -0]
d = 1 / -Inf
f = [1e-20 1]
g = [1e-20; 1e20]
h = 1e-20
k = [1 1e-3; 1e3 1]
m = [1e-3 1e-4 1e-5]
n = [1 0.1 0.01 0.001 0.0001 0.00001]
p = 5e-324
q = [0.5 0.25 0.125 0.0625 0.03125]
printf("done\n");
