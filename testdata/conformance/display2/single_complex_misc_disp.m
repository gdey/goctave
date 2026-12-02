% single complex, mixed class results, and class of displayed values
a = single(1) + 2i
b = single([1+2i 3.5])
c = single(1) + 1
class(c)
d = int8(1) + 1.7
class(d)
f = true + 1
class(f)
g = 'a' + 1
class(g)
h = single(1) + int8(1)
class(h)
k = [single(1.5) 2.5]
class(k)
m = [int8(1) 2.7]
n = ['a' 66]
p = [true 2]
q = {single(1), int8(1)}
printf("done\n");
