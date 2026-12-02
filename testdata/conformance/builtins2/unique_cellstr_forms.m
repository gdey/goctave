% unique on cell arrays of strings
c = {'b', 'a', 'c', 'a', 'b'};
a = unique(c)
[u, i, j] = unique(c)
try, [u, i, j] = unique(c, 'first'), catch err, disp(err.message); end
try, [u, i, j] = unique(c, 'stable'), catch err, disp(err.message); end
d = unique(c')
[u, i, j] = unique(c')
try, f = unique({}), catch err, disp(err.message); end
try, g = unique({'a'}), catch err, disp(err.message); end
try, h = unique({'a', 'A', 'a '}), catch err, disp(err.message); end
try, k = unique({'', 'a', ''}), catch err, disp(err.message); end
try, m = unique({'b', 'a'; 'a', 'b'}), catch err, disp(err.message); end
try, n = unique({1, 2}), catch err, disp(err.message); end
try, p = unique({'a', 1}), catch err, disp(err.message); end
try, q = unique(['ab'; 'cd'; 'ab'], 'rows'), catch err, disp(err.message); end
try, r = unique('mississippi'), catch err, disp(err.message); end
try, [u, i, j] = unique('abca'), catch err, disp(err.message); end
printf("done\n");
