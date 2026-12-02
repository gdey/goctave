% strjoin, ostrsplit, mat2cell-free joining forms
a = strjoin({'a', 'b', 'c'})
b = strjoin({'a', 'b', 'c'}, ',')
c = strjoin({'a', 'b', 'c'}, ', ')
d = strjoin({'a'}, ',')
try, f = strjoin({}, ','), catch err, disp(err.message); end
try, g = size(strjoin({}, ',')), catch err, disp(err.message); end
h = strjoin({'a', 'b'}, '')
k = strjoin({'a', 'b'}, '\n')
m = double(strjoin({'a', 'b'}, "\n"))
n = ostrsplit('a:b;c', ':;')
p = ostrsplit('a::b', ':')
q = ostrsplit('a::b', ':', true)
try, r = strjoin({'a', 'b'}, {'-'}), catch err, disp(err.message); end
try, s = strjoin({'a', 'b', 'c'}, {'1', '2'}), catch err, disp(err.message); end
try, t = strjoin({'a'; 'b'}, ','), catch err, disp(err.message); end
try, u = strjoin('abc', ','), catch err, disp(err.message); end
try, v = strjoin({1, 2}, ','), catch err, disp(err.message); end
try, w = strjoin({'a', 'b'}, 5), catch err, disp(err.message); end
try, x = strjoin({'a', '', 'b'}, '-'), catch err, disp(err.message); end
try, y = strjoin({'', ''}, '-'), catch err, disp(err.message); end
try, z = strjoin({'a', 'b'}, '%d'), catch err, disp(err.message); end
try, strjoin({'a', 'b'}, '\t'), catch err, disp(err.message); end
try, double(strjoin({'a', 'b'}, '\t')), catch err, disp(err.message); end
try, strjoin({'a', 'b'}, '\\'), catch err, disp(err.message); end
try, ostrsplit('abc', ''), catch err, disp(err.message); end
try, ostrsplit('', ':'), catch err, disp(err.message); end
try, ostrsplit(['a:b'; 'c:d'], ':'), catch err, disp(err.message); end
try, ostrsplit('a b', ' '), catch err, disp(err.message); end
try, strjoin(strsplit('a-b-c', '-'), '+'), catch err, disp(err.message); end
try, strjoin(cellfun(@(x) num2str(x), {1, 2, 3}, 'UniformOutput', false), ', '), catch err, disp(err.message); end
printf("done\n");
