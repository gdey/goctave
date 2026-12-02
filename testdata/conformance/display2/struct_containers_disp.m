% structs with matrix, cell and handle fields
s.m = magic(3);
s.c = {1, 'two'};
s.h = @sin;
s.g = @(x) x + 1;
s
t.cc = {{1}};
t.e = {};
t.z = zeros(0, 3);
t.st = struct('a', {1, 2});
t
u = struct('c', {{1, 2, 3}})
v = struct('a', {{}})
printf("done\n");
