% structs with matrix fields, nested structs, struct arrays
t.a = 1;
t.v = [1 2 3];
t
s.name = 'box';
s.dim.w = 3;
s.dim.h = 4;
s
r = struct('a', {1, 2}, 'b', 'x')
printf("done\n");
