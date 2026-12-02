% fieldnames, isfield, rmfield, orderfields, numfields
s = struct('b', 1, 'a', 2, 'c', 3);
a = fieldnames(s)
b = isfield(s, 'a')
c = isfield(s, 'z')
d = isfield(s, {'a', 'z', 'c'})
f = rmfield(s, 'a')
g = orderfields(s)
h = numfields(s)
k = isfield(5, 'a')
m = isfield(s, 5)
n = fieldnames(struct())
p = size(fieldnames(struct()))
q = numfields(struct())
r = numfields(5)
try, t = rmfield(s, {'a', 'b'}), catch err, disp(err.message); end
try, u = rmfield(s, 'zz'), catch err, disp(err.message); end
try, v = rmfield(s, {'a', 'zz'}), catch err, disp(err.message); end
try, [o, perm] = orderfields(s), catch err, disp(err.message); end
try, w = orderfields(s, {'c', 'a', 'b'}), catch err, disp(err.message); end
try, x = orderfields(s, [3 1 2]), catch err, disp(err.message); end
try, y = orderfields(s, struct('a', 0, 'c', 0, 'b', 0)), catch err, disp(err.message); end
try, z = orderfields(s, {'a', 'b'}), catch err, disp(err.message); end
try, fieldnames(struct('a', {1, 2})), catch err, disp(err.message); end
try, isfield(struct('a', {1, 2}), 'a'), catch err, disp(err.message); end
try, isfield(s, {'a'; 'b'}), catch err, disp(err.message); end
try, isfield(s, {'a', 5}), catch err, disp(err.message); end
try, isfield(s, 'a', 'b'), catch err, disp(err.message); end
try, isfield({}, 'a'), catch err, disp(err.message); end
try, fieldnames(s)', catch err, disp(err.message); end
try, class(fieldnames(s)), catch err, disp(err.message); end
try, isstruct(s), catch err, disp(err.message); end
try, isstruct({}), catch err, disp(err.message); end
try, isfield(s, ''), catch err, disp(err.message); end
try, isfield(s, 'A'), catch err, disp(err.message); end
try, numfields(struct('a', {})), catch err, disp(err.message); end
try, isempty(fieldnames(struct('a', {}))), catch err, disp(err.message); end
try, rmfield(struct('a', {1, 2}, 'b', 0), 'b'), catch err, disp(err.message); end
printf("done\n");
