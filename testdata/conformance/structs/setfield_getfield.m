% setfield and getfield
s = struct('a', 1);
s = setfield(s, 'b', 2);
printf("%d %d\n", getfield(s, 'a'), getfield(s, 'b'));
s.in.x = 5;
printf("%d\n", getfield(s, 'in', 'x'));
s = setfield(s, 'in', 'x', 6);
printf("%d\n", s.in.x);
t = setfield(struct(), 'new', 'v');
disp(t.new);
u = s;
u = setfield(u, 'a', 100);
printf("%d %d\n", s.a, u.a);
name = 'b';
printf("%d\n", getfield(s, name));
setfield(s, 'a', -1);
printf("%d\n", s.a);
