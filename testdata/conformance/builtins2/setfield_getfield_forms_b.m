% setfield, getfield, dynamic fields, isrow-type predicates on structs
s = struct('a', 1, 'b', struct('c', [10 20 30]));
a = getfield(s, 'a')
b = getfield(s, 'b', 'c')
try, c = getfield(s, 'b', 'c', {2}), catch err, disp(err.message); end
try, d = setfield(s, 'a', 5), catch err, disp(err.message); end
try, f = setfield(s, 'z', 'new'), catch err, disp(err.message); end
try, g = setfield(s, 'b', 'c', 99), catch err, disp(err.message); end
try, h = setfield(s, 'b', 'c', {2}, 99); catch err, disp(err.message); end
try, h.b.c, catch err, disp(err.message); end
try, k = getfield(s, 'nope'), catch err, disp(err.message); end
try, m = getfield(s), catch err, disp(err.message); end
try, n = setfield(s, 'a'), catch err, disp(err.message); end
try, p = setfield(5, 'a', 1), catch err, disp(err.message); end
try, q = getfield(struct('a', {1, 2}), {2}, 'a'), catch err, disp(err.message); end
try, r = setfield(struct('a', {1, 2}), {2}, 'a', 9); catch err, disp(err.message); end
try, r(2), catch err, disp(err.message); end
try, t = s.('a'), catch err, disp(err.message); end
try, fn = 'b'; u = s.(fn).c, catch err, disp(err.message); end
try, v = s.(['a']), catch err, disp(err.message); end
try, w = s.(strcat('b')).c(end), catch err, disp(err.message); end
try, x = isrow(s), catch err, disp(err.message); end
try, y = isscalar(s), catch err, disp(err.message); end
try, z = isvector(struct('a', {1, 2})), catch err, disp(err.message); end
try, s.('new field') = 1, catch err, disp(err.message); end
try, s.('x1') = 1; catch err, disp(err.message); end
try, fieldnames(s)', catch err, disp(err.message); end
try, substruct('.', 'a'), catch err, disp(err.message); end
try, subsref(s, substruct('.', 'b', '.', 'c', '()', {2})), catch err, disp(err.message); end
try, subsasgn(s, substruct('.', 'a'), 7), catch err, disp(err.message); end
printf("done\n");
