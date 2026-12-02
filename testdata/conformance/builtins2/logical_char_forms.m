% logical(), true/false ctor, char/double conversions
a = logical([1 0 2 -1 0.5])
b = logical(5)
c = logical([])
d = true(2, 3)
f = false(1, 3)
g = char(65:70)
h = double('a')
k = double('hello')
try, m = logical('a'), catch err, disp(err.message); end
n = true + true
p = class(true + true)
q = true * 3
r = [true false] + [true true]
s = -true
t = class(-true)
u = true & 5
v = class(!5)
w = true(0)
x = size(true(2, 0))
try, y = logical(NaN), catch err, disp(err.message); end
try, z = logical({1}), catch err, disp(err.message); end
try, logical(int8([1 0])), catch err, disp(err.message); end
try, logical(single(0.1)), catch err, disp(err.message); end
try, logical(1 + 2i), catch err, disp(err.message); end
try, logical(''), catch err, disp(err.message); end
try, class(logical('')), catch err, disp(err.message); end
try, true(2, 2)(1, :), catch err, disp(err.message); end
try, true(1, 2) == [1 1], catch err, disp(err.message); end
try, isequal(true, 1), catch err, disp(err.message); end
try, true == 1, catch err, disp(err.message); end
try, class(true == 1), catch err, disp(err.message); end
try, true > false, catch err, disp(err.message); end
try, true / 2, catch err, disp(err.message); end
try, class(true / 2), catch err, disp(err.message); end
try, true ^ 2, catch err, disp(err.message); end
try, xor(true, 1), catch err, disp(err.message); end
try, class([true 'a']), catch err, disp(err.message); end
try, [true 'a'] == [1 97], catch err, disp(err.message); end
try, double([true 'a']), catch err, disp(err.message); end
try, char(true + 64), catch err, disp(err.message); end
try, class(true:3), catch err, disp(err.message); end
try, true:3, catch err, disp(err.message); end
try, class(any([1 2])), catch err, disp(err.message); end
try, logical([1 2; 0 0]), catch err, disp(err.message); end
try, islogical(logical(1)), catch err, disp(err.message); end
try, islogical(1), catch err, disp(err.message); end
printf("done\n");
