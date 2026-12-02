% strsplit: delimiters, CollapseDelimiters, edge cases
a = strsplit('a,b,c', ',')
b = strsplit('a b  c')
c = strsplit('a,,b', ',')
d = strsplit('a,,b', ',', 'CollapseDelimiters', false)
f = strsplit(',a,b,', ',')
g = strsplit('abc', ',')
h = strsplit('', ',')
k = strsplit('a,b;c', {',', ';'})
m = strsplit('a--b-c', '--')
n = strsplit('a1b22c', {'1', '22'})
[parts, matches] = strsplit('a,b;c', {',', ';'})
p = strsplit('a  b', ' ', 'CollapseDelimiters', false)
q = size(strsplit('', ','))
try, r = strsplit('a,b', ''), catch err, disp(err.message); end
try, s = strsplit('abc', 'abc'), catch err, disp(err.message); end
try, t = strsplit(',', ','), catch err, disp(err.message); end
try, u = strsplit('a\tb', '\t'), catch err, disp(err.message); end
try, v = strsplit("a\tb", '\t'), catch err, disp(err.message); end
try, w = strsplit('a.b', '.'), catch err, disp(err.message); end
try, x = strsplit('a1b2c', '\d', 'DelimiterType', 'RegularExpression'), catch err, disp(err.message); end
try, y = strsplit('a b', ' ', 'collapsedelimiters', true), catch err, disp(err.message); end
try, z = strsplit({'a b'}), catch err, disp(err.message); end
try, strsplit('aXbxc', 'x'), catch err, disp(err.message); end
try, strsplit('a||b', '|'), catch err, disp(err.message); end
try, strsplit('a||b', '||'), catch err, disp(err.message); end
try, strsplit('a b', {' '}), catch err, disp(err.message); end
try, strsplit('a,b', ',', 'BadOpt', 1), catch err, disp(err.message); end
try, strsplit(5, ','), catch err, disp(err.message); end
try, strsplit('a,b', 5), catch err, disp(err.message); end
try, strsplit('  a  '), catch err, disp(err.message); end
try, numel(strsplit('a b c d')), catch err, disp(err.message); end
try, strsplit('a,b,c', ','){2}, catch err, disp(err.message); end
try, strsplit("line1\nline2", "\n"), catch err, disp(err.message); end
printf("done\n");
