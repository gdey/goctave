% regexp output selection and ordering
s = 'ab12cd345';
[tok, mat] = regexp(s, '(\d)(\d)', 'tokens', 'match')
[mat, tok] = regexp(s, '(\d)(\d)', 'match', 'tokens')
[s1, e1] = regexp(s, '\d+')
[s1, e1, te, mat, tok, nm, sp] = regexp(s, '\d+')
m = regexp(s, '\d+', 'match')
t = regexp(s, '([a-z]+)(\d+)', 'tokens')
st = regexp(s, '\d+', 'start')
en = regexp(s, '\d+', 'end')
sp = regexp(s, '\d+', 'split')
te = regexp(s, '([a-z]+)(\d+)', 'tokenExtents')
m1 = regexp(s, '\d+', 'match', 'once')
t1 = regexp(s, '([a-z]+)(\d+)', 'tokens', 'once')
s2 = regexp(s, '\d+', 'start', 'once')
n0 = regexp(s, 'x', 'match')
n1 = regexp(s, 'x', 'match', 'once')
n2 = regexp(s, 'x', 'tokens')
n3 = regexp(s, 'x', 'tokens', 'once')
n4 = regexp(s, 'x', 'start')
n5 = regexp(s, 'x', 'split')
try, n6 = regexp(s, 'x', 'start', 'once'), catch err, disp(err.message); end
try, n7 = regexp(s, 'x', 'names'), catch err, disp(err.message); end
try, [a, b] = regexp(s, '\d+', 'once'), catch err, disp(err.message); end
try, [a, b] = regexp(s, '\d+', 'match', 'once', 'start'), catch err, disp(err.message); end
try, c = regexp('', 'a', 'match'), catch err, disp(err.message); end
try, d = regexp('', '', 'match'), catch err, disp(err.message); end
try, f = regexp('abc', '', 'match'), catch err, disp(err.message); end
try, g = regexp('abc', '', 'start'), catch err, disp(err.message); end
try, h = regexp({'a1', 'b22'}, '\d+', 'match'), catch err, disp(err.message); end
try, k = regexp('a1', {'\d', '[a-z]'}, 'match'), catch err, disp(err.message); end
try, size(regexp(s, 'x', 'match')), catch err, disp(err.message); end
try, size(regexp(s, 'x', 'tokens')), catch err, disp(err.message); end
printf("done\n");
