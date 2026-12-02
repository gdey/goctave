% anonymous function text: indexing, strings, matrices, ranges
f1 = @(x) x(1)
f2 = @(x) x(end)
f3 = @(x) x(2:end, :)
f4 = @(c) c{1}
f5 = @(s) s.name
f6 = @(x) [x, 1; 2, 3]
f7 = @(x) {x, 'a'}
f9 = @(x) "dq"
f10 = @(x) 1:x
f11 = @(x) 1:2:x
f12 = @(x) [1 2 3]
f13 = @(x) [x' x']
f14 = @(s) s.("dyn")
f15 = @(x) x(:)'
f16 = @(x) []
f17 = @(x) {}
printf("done\n");
