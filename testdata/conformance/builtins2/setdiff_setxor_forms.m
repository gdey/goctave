% setdiff and setxor with index outputs and cellstr
a = setdiff([5 3 1 2 3], [2 9])
[d, i] = setdiff([5 3 1 2 3], [2 9])
b = setdiff([5; 3; 1], [3])
c = setdiff([1 2 3], [1 2 3])
f = setdiff([], [1 2])
g = setdiff([1 2], [])
h = setxor([1 2 3], [2 3 4])
[x, ia, ib] = setxor([1 2 3], [2 3 4])
k = setdiff({'a', 'b', 'c'}, {'b'})
m = setxor({'a', 'b'}, {'b', 'c'})
try, [d, i] = setdiff({'c', 'a', 'b'}, {'b'}), catch err, disp(err.message); end
try, n = setdiff([1 2; 3 4; 5 6], [3 4], 'rows'), catch err, disp(err.message); end
try, p = setdiff('hello', 'l'), catch err, disp(err.message); end
try, q = setdiff([3 1 2], 2, 'stable'), catch err, disp(err.message); end
try, r = setxor([1; 2], [2; 3]), catch err, disp(err.message); end
try, s = setxor([1 2], [2; 3]), catch err, disp(err.message); end
try, t = setdiff([1 2 3], {'a'}), catch err, disp(err.message); end
try, u = setdiff({'a', 'b'}, 'a'), catch err, disp(err.message); end
try, v = setxor([], []), catch err, disp(err.message); end
try, w = setdiff([1 NaN 2], NaN), catch err, disp(err.message); end
try, y = setdiff([1 1 2 2 3], 1), catch err, disp(err.message); end
printf("done\n");
