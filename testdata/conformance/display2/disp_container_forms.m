% disp of strings, cells, structs and handles
disp('abc')
disp("dq")
disp(['ab'; 'cd'])
disp({1, 2})
disp({1, 'a'; [1 2 3], {2}})
disp({})
s.a = 1;
s.b = 'x';
disp(s)
disp(struct('a', {1, 2}))
disp(@sin)
disp(@(x) x + 1)
disp({@sin})
t.in.v = 1;
disp(t)
disp(eye(2))
disp(reshape(1:8, 2, 2, 2))
printf("done\n");
