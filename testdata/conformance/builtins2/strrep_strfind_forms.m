% strrep and strfind forms
a = strrep('hello world', 'o', '0')
b = strrep('aaa', 'aa', 'b')
c = strrep('abc', 'x', 'y')
try, d = strrep('abc', '', 'y'), catch err, disp(err.message); end
f = strrep('abc', 'b', '')
g = strrep({'ab', 'cb'}, 'b', 'X')
h = strrep('', 'a', 'b')
k = size(strrep('', 'a', 'b'))
m = strfind('abcabc', 'bc')
n = strfind('abc', 'x')
p = strfind('aaaa', 'aa')
try, q = strfind('abc', ''), catch err, disp(err.message); end
r = strfind('', 'a')
s = strfind({'abc', 'bcd', 'x'}, 'bc')
t = size(strfind('abc', 'x'))
u = strfind('abc', 'abcd')
try, v = strrep('abc', 'B', 'x'), catch err, disp(err.message); end
try, w = strrep('abc', 'abc', 'abcabc'), catch err, disp(err.message); end
try, x = strrep('a.b', '.', '\.'), catch err, disp(err.message); end
try, y = strrep(5, 'a', 'b'), catch err, disp(err.message); end
try, z = strrep('abc', 'a', 5), catch err, disp(err.message); end
try, strrep({'a', 1}, 'a', 'b'), catch err, disp(err.message); end
try, strrep('abc', {'a'}, 'b'), catch err, disp(err.message); end
try, strrep(['ab'; 'cb'], 'b', 'X'), catch err, disp(err.message); end
try, strfind('abc', 'b', 'overlaps', false), catch err, disp(err.message); end
try, strfind('aaaa', 'aa', 'overlaps', false), catch err, disp(err.message); end
try, strfind('abc', ['b'; 'c']), catch err, disp(err.message); end
try, strfind(['abc'; 'bcd'], 'b'), catch err, disp(err.message); end
try, strfind('abc', 98), catch err, disp(err.message); end
try, strfind({'a', 1}, 'a'), catch err, disp(err.message); end
try, strfind('abc', {'a'}), catch err, disp(err.message); end
try, size(strfind('', '')), catch err, disp(err.message); end
try, strfind('abc', 'c')(end), catch err, disp(err.message); end
try, strrep('aXbXc', 'X', ', '), catch err, disp(err.message); end
try, strrep("a\nb", "\n", ' '), catch err, disp(err.message); end
try, strrep('abab', 'ab', 'ba'), catch err, disp(err.message); end
printf("done\n");
