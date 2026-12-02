% nested structs two and three levels deep
a.b.c = 1
x.p = 1;
x.q.r = 'two';
x.q.s.t = [1 2 3];
x
y = struct('in', struct('deep', struct('v', 5)))
z.list = {1, 'a'};
z.sub.list = {2, {3}};
z
w.a.b.c.d = 1
printf("done\n");
