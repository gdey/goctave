% display after transpose of various kinds
a = [1 2 3]'
b = [1; 2; 3]'
c = 'abc'
c'
d = {1, 2, 3}'
f = [1+2i 3]'
g = [1 2; 3 4]'
h = true(1, 3)'
k = int8([1 2 3])'
m = (1:3)'
n = single([1.5 2.5])'
s = struct('a', {1, 2})'
printf("done\n");
