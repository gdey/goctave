% zeros/ones with class arguments and odd dimension arguments
a = zeros(2)
b = zeros(2, 3)
c = zeros([2 3])
d = zeros(2, 3, 'int8')
f = ones(2, 'single')
g = ones(1, 3, 'uint16')
h = zeros(0, 3)
k = zeros(-1, 3)
m = zeros(2, -5)
n = ones(1, 1, 3)
try, p = zeros(2, 3, 'like', int8(1)), catch err, disp(err.message); end
try, q = ones(2, 'like', single(1)), catch err, disp(err.message); end
try, r = zeros(2, 'logical'), catch err, disp(err.message); end
try, s = ones(2, 'char'), catch err, disp(err.message); end
try, t = zeros([2 3], 'int32'), catch err, disp(err.message); end
try, u = zeros(2.0, 3.0), catch err, disp(err.message); end
try, v = zeros(int8(2), int8(2)), catch err, disp(err.message); end
try, w = zeros(true, 2), catch err, disp(err.message); end
try, x = zeros([]), catch err, disp(err.message); end
try, y = ones(), catch err, disp(err.message); end
try, z = zeros('int8'), catch err, disp(err.message); end
class(zeros(2, 'int8'))
size(zeros(3, 0, 2))
size(ones(2, 3, 0))
try, zeros(1, 2, 3, 'double')(1, 2, 3), catch err, disp(err.message); end
try, ones(2, 3)(end), catch err, disp(err.message); end
try, zeros(2)(:)', catch err, disp(err.message); end
printf("done\n");
