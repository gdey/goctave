% strcmp, strcmpi, strncmp, strncmpi on mixed argument kinds
a = strcmp('abc', 'abc')
b = strcmp('abc', 'ABC')
c = strcmpi('abc', 'ABC')
d = strncmp('abcdef', 'abcxyz', 3)
f = strncmpi('ABCdef', 'abcxyz', 3)
g = strcmp('abc', {'abc', 'x', 'abc'})
h = strcmp({'a', 'b'}, {'a', 'c'})
k = strcmp({'a'; 'b'}, 'a')
m = strcmp('a', 97)
n = strcmp(97, 97)
p = strcmp('', '')
q = strcmp('', [])
r = strcmp([], [])
s = strcmp('abc', ['abc'; 'abc'])
t = strcmp({'a', 1}, 'a')
u = strcmp('abc', 'abc ')
v = strncmp('abc', 'abd', 5)
w = strncmp('ab', 'abc', 3)
try, x = strncmp('abc', 'abd', 0), catch err, disp(err.message); end
y = strcmp({'a', 'b'; 'c', 'a'}, 'a')
try, z = strcmp({'a', 'b'}, {'a', 'b', 'c'}), catch err, disp(err.message); end
try, strcmp('a'), catch err, disp(err.message); end
try, strcmp('a', 'a', 'a'), catch err, disp(err.message); end
try, strncmp('abc', 'abd'), catch err, disp(err.message); end
try, strncmp('abc', 'abd', -1), catch err, disp(err.message); end
try, strncmp('abc', 'abd', 2.5), catch err, disp(err.message); end
try, strncmp({'abc', 'abd'}, 'ab', 2), catch err, disp(err.message); end
try, strcmpi({'A', 'b'}, {'a', 'B'}), catch err, disp(err.message); end
try, strcmp("abc", 'abc'), catch err, disp(err.message); end
try, strcmp({'a'}, {'a'}), catch err, disp(err.message); end
try, strcmp({}, 'a'), catch err, disp(err.message); end
try, strcmp({}, {}), catch err, disp(err.message); end
try, size(strcmp({}, 'a')), catch err, disp(err.message); end
try, strcmp(struct('a', 1), 'a'), catch err, disp(err.message); end
try, strcmp(['ab'; 'cd'], ['ab'; 'cd']), catch err, disp(err.message); end
try, strcmp(['ab'; 'cd'], {'ab'; 'cd'}), catch err, disp(err.message); end
try, strcmp('a', {'a', {'a'}}), catch err, disp(err.message); end
try, strcmpi(1, 1), catch err, disp(err.message); end
try, strncmpi('ABC', 'abd', 2), catch err, disp(err.message); end
try, validatestring('app', {'apple', 'pear'}), catch err, disp(err.message); end
printf("done\n");
