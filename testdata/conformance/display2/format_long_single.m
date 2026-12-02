% format long for single precision
format long
a = single(pi)
b = single(1/3)
c = single([1.5 2.5])
d = single([pi; exp(1)])
f = single(100000.5)
g = single(1e10)
h = single(1/3 + 2i/3)
k = single(5)
format short
a
d
printf("done\n");
