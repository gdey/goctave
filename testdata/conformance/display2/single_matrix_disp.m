% single precision matrices
a = single([1 2 3])
b = single([1.5 2.5])
c = single([1 2; 3 4]) / 3
d = single([1e5 1.5])
f = single([0.001 1000])
g = single([1; NaN; Inf])
h = single(1:5)
k = single([1e10 1])
m = single([-1.5 2])
n = single(magic(3))
p = single(zeros(2, 2))
q = single(pi) * [1 10 100]
printf("done\n");
