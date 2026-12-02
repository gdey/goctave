% structs with no fields and empty struct arrays
a = struct()
b = struct('a', {})
c = repmat(struct(), 1, 3)
d = repmat(struct('a', 1), 0, 3)
f.g = struct()
h = {struct()}
k = struct('a', {}, 'b', {})
size(k)
try, m = struct([]), catch err, disp(err.message); end
printf("done\n");
