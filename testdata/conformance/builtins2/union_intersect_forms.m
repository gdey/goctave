% union and intersect with index outputs and cellstr
a = union([3 1 2], [2 5 1])
[u, ia, ib] = union([3 1 2], [2 5 1])
b = union([3; 1], [2; 1])
try, c = union([3 1], [2; 1]), catch err, disp(err.message); end
d = intersect([3 1 2 2], [2 5 1])
[u, ia, ib] = intersect([3 1 2 2], [2 5 1])
f = intersect([1 2], [3 4])
g = intersect([1; 2], [2; 3])
try, h = intersect([1 2], [2; 3]), catch err, disp(err.message); end
k = union([], [1 2])
m = union([], [])
n = intersect([], [1 2])
p = union({'b', 'a'}, {'c', 'a'})
q = intersect({'b', 'a'}, {'c', 'a'})
try, [u, ia, ib] = union({'b', 'a'}, {'c', 'a'}), catch err, disp(err.message); end
try, [u, ia, ib] = intersect({'b', 'a'}, {'c', 'a'}), catch err, disp(err.message); end
try, r = union([1 2; 3 4], [3 4; 5 6], 'rows'), catch err, disp(err.message); end
try, s = intersect([1 2; 3 4], [3 4; 5 6], 'rows'), catch err, disp(err.message); end
try, t = union('abc', 'bcd'), catch err, disp(err.message); end
try, v = intersect('abc', 'bcd'), catch err, disp(err.message); end
try, w = union({'a'}, 'b'), catch err, disp(err.message); end
try, x = union([1 2], {'a'}), catch err, disp(err.message); end
try, y = union([3 1 2], [2 5 1], 'stable'), catch err, disp(err.message); end
try, z = intersect([3 1 2], [2 3], 'stable'), catch err, disp(err.message); end
try, union([1 1 2], [2 2 3]), catch err, disp(err.message); end
printf("done\n");
