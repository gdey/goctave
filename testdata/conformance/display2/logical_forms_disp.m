% logical scalars, matrices and results of comparisons
a = true
b = false
c = [true false]
d = [true; false; true]
f = [1 2; 3 4] > 2
g = true(2, 3)
h = false(2)
k = logical([1 0 2])
m = !c
n = ~[1 0 0]
p = true(0, 1)
q = [1 2 3] == [1 5 3]
r = c & [true true]
s = xor(true, false)
t = true + true
u = -true
printf("done\n");
