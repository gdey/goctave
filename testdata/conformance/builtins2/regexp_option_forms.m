% regexp options: ignorecase, once, lineanchors, dotall, freespacing, etc.
try, a = regexp('Hello', 'h', 'match'), catch err, disp(err.message); end
try, b = regexp('Hello', 'h', 'match', 'ignorecase'), catch err, disp(err.message); end
try, c = regexpi('Hello', 'h', 'match'), catch err, disp(err.message); end
try, d = regexp('Hello', '(?i)h', 'match'), catch err, disp(err.message); end
try, f = regexp("ab\ncd", '^c', 'match'), catch err, disp(err.message); end
try, g = regexp("ab\ncd", '^c', 'match', 'lineanchors'), catch err, disp(err.message); end
try, h = regexp("ab\ncd", 'b$', 'match', 'lineanchors'), catch err, disp(err.message); end
try, k = regexp("ab\ncd", 'b.c', 'match'), catch err, disp(err.message); end
try, m = regexp("ab\ncd", 'b.c', 'match', 'dotexceptnewline'), catch err, disp(err.message); end
try, n = regexp("ab\ncd", 'b.c', 'match', 'dotall'), catch err, disp(err.message); end
try, p = regexp('a b', 'a b', 'match', 'freespacing'), catch err, disp(err.message); end
try, q = regexp('ab', 'a b', 'match', 'freespacing'), catch err, disp(err.message); end
try, r = regexp('a b', 'a b', 'match', 'literalspacing'), catch err, disp(err.message); end
try, s = regexp('Hello', 'h', 'match', 'matchcase'), catch err, disp(err.message); end
try, t = regexp('aXbxc', 'x', 'split', 'ignorecase'), catch err, disp(err.message); end
try, u = regexp('abc', 'B', 'start', 'ignorecase'), catch err, disp(err.message); end
try, v = regexp('abc', 'b', 'badoption'), catch err, disp(err.message); end
try, w = regexp('abc', 'b', 'match', 'once', 'ignorecase'), catch err, disp(err.message); end
try, x = regexp('a.b', '.', 'match'), catch err, disp(err.message); end
try, y = regexp('a.b', '\.', 'match'), catch err, disp(err.message); end
try, z = regexp('aaa', 'a*?', 'match'), catch err, disp(err.message); end
try, regexp('aaa', 'a+?', 'match'), catch err, disp(err.message); end
try, regexp('aaa', 'a{2}', 'match'), catch err, disp(err.message); end
try, regexp('aaa', 'a{2,}', 'match'), catch err, disp(err.message); end
try, regexp('abc', '[^b]', 'match'), catch err, disp(err.message); end
try, regexp('a1_b', '\w+', 'match'), catch err, disp(err.message); end
try, regexp('a b', '\s', 'start'), catch err, disp(err.message); end
try, regexp('a b', '\S+', 'match'), catch err, disp(err.message); end
try, regexp('ab12', '\D+', 'match'), catch err, disp(err.message); end
try, regexp('one two', '\<t', 'start'), catch err, disp(err.message); end
try, regexp('one two', 'e\>', 'start'), catch err, disp(err.message); end
try, regexp('one two', '\bt', 'start'), catch err, disp(err.message); end
try, regexp('abc', 'a|c', 'match'), catch err, disp(err.message); end
try, regexp('abc', '(a|c)', 'tokens'), catch err, disp(err.message); end
try, regexp('abc', '(?:a|c)', 'tokens'), catch err, disp(err.message); end
printf("done\n");
