% index, rindex, substr-free position helpers, and related lookups
try, a = index('abcabc', 'b'), catch err, disp(err.message); end
try, b = rindex('abcabc', 'b'), catch err, disp(err.message); end
try, c = index('abc', 'x'), catch err, disp(err.message); end
try, d = rindex('abc', 'x'), catch err, disp(err.message); end
try, f = index('abcabc', 'bc'), catch err, disp(err.message); end
try, g = rindex('abcabc', 'bc'), catch err, disp(err.message); end
try, h = index('abcabc', 'b', 'last'), catch err, disp(err.message); end
try, k = index('abcabc', 'b', 'first'), catch err, disp(err.message); end
try, m = index({'abc', 'cba'}, 'b'), catch err, disp(err.message); end
try, n = index('', 'a'), catch err, disp(err.message); end
try, p = index('abc', ''), catch err, disp(err.message); end
try, q = rindex({'abab', 'ba'}, 'a'), catch err, disp(err.message); end
try, r = index(5, 'a'), catch err, disp(err.message); end
try, s = index('abc', 5), catch err, disp(err.message); end
try, t = index(['abc'; 'cab'], 'a'), catch err, disp(err.message); end
try, u = strchr('hello', 'l'), catch err, disp(err.message); end
try, v = strchr('hello', 'lo'), catch err, disp(err.message); end
try, [i1, j1] = strchr('hello', 'l'), catch err, disp(err.message); end
try, w = strncmp('hello', 'help', 3), catch err, disp(err.message); end
try, x = substr('hello', 2, 3), catch err, disp(err.message); end
try, y = regexp('hello', 'l'), catch err, disp(err.message); end
try, z = any('hello' == 'l'), catch err, disp(err.message); end
try, find('hello' == 'l'), catch err, disp(err.message); end
try, find('hello' == 'l', 1), catch err, disp(err.message); end
try, length('hello'), catch err, disp(err.message); end
try, columns('hello'), catch err, disp(err.message); end
try, numel('hello'), catch err, disp(err.message); end
try, ostrsplit('a b', ' '){end}, catch err, disp(err.message); end
try, fliplr('hello'), catch err, disp(err.message); end
try, 'hello'(end:-1:1), catch err, disp(err.message); end
try, 'hello'([1 end]), catch err, disp(err.message); end
printf("done\n");
