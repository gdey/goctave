% struct arrays of several shapes
a = struct('x', {1, 2, 3})
b = repmat(struct('p', 0, 'q', 'z'), 2, 2)
c = struct('x', {})
d = struct('x', {1; 2})
a(2)
a(2).x
f = a(1:2)
g = struct('m', {[1 2 3], 'abc'})
g(2)
printf("done\n");
