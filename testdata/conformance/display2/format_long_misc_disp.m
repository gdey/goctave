% format long does not change ints, bools, chars; cells and structs follow it
format long
a = int8(5)
b = true
c = 'abc'
d = {pi, 1/3}
s.x = pi
f = uint8([1 2 3])
g = {single(pi)}
format short
d
s
printf("done\n");
