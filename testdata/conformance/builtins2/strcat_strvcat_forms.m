% strcat, strvcat, char, vertcat on strings and cells
a = strcat('ab', 'cd')
b = strcat('ab ', 'cd')
c = strcat('ab', ' cd')
d = strcat({'ab '}, 'cd')
f = strcat({'a', 'b'}, 'x')
g = strcat({'a', 'b'}, {'c', 'd'})
h = strcat('a', 'b', 'c')
k = strcat('ab')
m = strvcat('a', 'bcd')
n = char('a', 'bcd')
p = strvcat('a', '', 'b')
q = char('a', '', 'b')
r = size(strvcat('a', '', 'b'))
s = size(char('a', '', 'b'))
t = strcat(['a '; 'b '], 'x')
u = [strcat('a ', 'b'), '|']
try, v = double(strcat('a', 1)), catch err, disp(err.message); end
try, w = strcat(1, 2), catch err, disp(err.message); end
try, x = strcat({'a'}, {'b', 'c'}), catch err, disp(err.message); end
try, y = strcat({'a', 'b'}, {'c'; 'd'}), catch err, disp(err.message); end
try, z = strcat('', ''), catch err, disp(err.message); end
try, size(strcat('', '')), catch err, disp(err.message); end
try, strcat({}, 'a'), catch err, disp(err.message); end
try, strcat('a', {}), catch err, disp(err.message); end
try, strcat("a\n", 'b'), catch err, disp(err.message); end
try, double(strcat("a\t", 'b')), catch err, disp(err.message); end
try, strcat('a', 'b', {'c'}), catch err, disp(err.message); end
try, char({'a', 'bb'}, 'ccc'), catch err, disp(err.message); end
try, char(65, 'b'), catch err, disp(err.message); end
try, char([65 66; 67 68]), catch err, disp(err.message); end
try, char({}), catch err, disp(err.message); end
try, size(char({})), catch err, disp(err.message); end
try, char(), catch err, disp(err.message); end
try, size(char('')), catch err, disp(err.message); end
try, strvcat({'a', 'bb'}, 'ccc'), catch err, disp(err.message); end
try, strvcat(65, 'b'), catch err, disp(err.message); end
try, strvcat(), catch err, disp(err.message); end
try, cstrcat('a ', 'b'), catch err, disp(err.message); end
try, cstrcat({'a'}, 'b'), catch err, disp(err.message); end
try, ['ab'; strvcat('cd')], catch err, disp(err.message); end
printf("done\n");
