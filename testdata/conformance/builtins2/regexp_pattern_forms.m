% lookahead, lookbehind, backreferences, lazy quantifiers, classes
try, a = regexp('price: 100 USD', '\d+(?= USD)', 'match'), catch err, disp(err.message); end
try, b = regexp('a1 b2', '(?<=b)\d', 'match'), catch err, disp(err.message); end
try, c = regexp('a1 b2', '(?<!b)\d', 'match'), catch err, disp(err.message); end
try, d = regexp('a1 b2', '\d(?! )', 'match'), catch err, disp(err.message); end
try, f = regexp('abab cdcd xyz', '(\w\w)\1', 'match'), catch err, disp(err.message); end
try, g = regexp('aa bb cd', '(\w)\1', 'tokens'), catch err, disp(err.message); end
try, h = regexp('<a><b>', '<.*>', 'match'), catch err, disp(err.message); end
try, k = regexp('<a><b>', '<.*?>', 'match'), catch err, disp(err.message); end
try, m = regexp('<a><b>', '<[^>]*>', 'match'), catch err, disp(err.message); end
try, n = regexp('abc123', '[[:alpha:]]+', 'match'), catch err, disp(err.message); end
try, p = regexp('abc123', '[[:digit:]]+', 'match'), catch err, disp(err.message); end
try, q = regexp('a-b_c', '[a\-_]', 'match'), catch err, disp(err.message); end
try, r = regexp('a]b', '[\]]', 'start'), catch err, disp(err.message); end
try, s = regexp('a^b', '[\^]', 'start'), catch err, disp(err.message); end
try, t = regexp('aAbB', '[A-Z]', 'match'), catch err, disp(err.message); end
try, u = regexp('1.5e3 2', '[\d.e]+', 'match'), catch err, disp(err.message); end
try, v = regexp('foo.bar', '^(\w+)\.(\w+)$', 'tokens'){1}, catch err, disp(err.message); end
try, w = regexp('abc', '(x)?abc', 'tokens'), catch err, disp(err.message); end
try, x = regexp('abc', '(x)?(a)', 'tokens'), catch err, disp(err.message); end
try, y = regexp('abc', '(x)|(a)', 'tokens'), catch err, disp(err.message); end
try, z = regexp('aaa', '(a)(a)?(a)?(a)?', 'tokens'), catch err, disp(err.message); end
try, regexp('abc', '^', 'start'), catch err, disp(err.message); end
try, regexp('abc', '$', 'start'), catch err, disp(err.message); end
try, regexp('abc', 'x*', 'start'), catch err, disp(err.message); end
try, regexp('abc', 'x*', 'match'), catch err, disp(err.message); end
try, regexp('a,b', ',', 'split'){:}, catch err, disp(err.message); end
try, regexp('ab', '(?<n>a)|(?<m>b)', 'names'), catch err, disp(err.message); end
try, regexp('a+b', 'a\+b', 'match'), catch err, disp(err.message); end
try, regexp('a+b', 'a+b', 'match'), catch err, disp(err.message); end
try, regexp('(x)', '\(x\)', 'match'), catch err, disp(err.message); end
try, regexp('a\b', '\\', 'start'), catch err, disp(err.message); end
try, regexp('caf', 'a(?#comment)f', 'match'), catch err, disp(err.message); end
try, regexp('aXb', 'a(?i)x(?-i)b', 'match'), catch err, disp(err.message); end
try, regexp('abc', '(?<first>a)(?<rest>.*)', 'names').rest, catch err, disp(err.message); end
printf("done\n");
