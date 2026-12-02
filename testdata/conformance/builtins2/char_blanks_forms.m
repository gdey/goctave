% blanks, repmat on strings, char codes
a = ['[' blanks(3) ']']
b = size(blanks(0))
c = double(blanks(2))
d = char(65:70)
f = char([72 101 108 108 111])
g = double('a')
h = double('AZaz09')
k = char(97)
m = ['a':'e']
n = char('a' + 1)
p = 'a' + 1
q = class('a' + 1)
r = class(['a' 'b'])
s = char(0) == 0
t = double(char(255))
u = repmat('-', 1, 10)
v = repmat('ab', 2, 2)
w = [repmat(' ', 1, 3) 'x']
try, x = double(char(256)), catch err, disp(err.message); end
try, y = double(char(-1)), catch err, disp(err.message); end
try, z = double(char(65.5)), catch err, disp(err.message); end
try, double(char(1e6)), catch err, disp(err.message); end
try, char([65 66]'), catch err, disp(err.message); end
try, char({65, 'a'}), catch err, disp(err.message); end
try, double(char(true)), catch err, disp(err.message); end
try, char(int8(65)), catch err, disp(err.message); end
try, char(single(65.2)), catch err, disp(err.message); end
try, char('a', 66, {'c'}), catch err, disp(err.message); end
try, blanks(2.5), catch err, disp(err.message); end
try, blanks([1 2]), catch err, disp(err.message); end
try, toascii('a'), catch err, disp(err.message); end
try, double("\n"), catch err, disp(err.message); end
try, char(10) == "\n", catch err, disp(err.message); end
try, ischar(char([])), catch err, disp(err.message); end
try, size(char([])), catch err, disp(err.message); end
try, size(char(zeros(2, 0))), catch err, disp(err.message); end
printf("done\n");
