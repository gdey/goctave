% isequal across types, shapes and containers
a = isequal(1, 1)
b = isequal([1 2 3], [1 2 3])
c = isequal([1 2 3], [1; 2; 3])
d = isequal('abc', 'abc')
f = isequal('a', 97)
g = isequal(1, true)
h = isequal(int8(1), 1)
k = isequal(single(1), 1)
m = isequal({1, 'a'}, {1, 'a'})
n = isequal({1, 'a'}, {1, 'b'})
p = isequal(struct('a', 1), struct('a', 1))
q = isequal(struct('a', 1, 'b', 2), struct('b', 2, 'a', 1))
r = isequal(NaN, NaN)
s = isequal([], [])
t = isequal([], zeros(0, 3))
u = isequal([], '')
v = isequal([], {})
w = isequal(1, 1, 1)
x = isequal(1, 1, 2)
y = isequal(0, -0)
z = isequal(1:3, [1 2 3])
try, isequal(@sin, @sin), catch err, disp(err.message); end
try, isequal('abc', {'abc'}), catch err, disp(err.message); end
try, isequal({}, cell(0, 1)), catch err, disp(err.message); end
try, isequal(struct(), struct()), catch err, disp(err.message); end
try, isequal(1 + 0i, 1), catch err, disp(err.message); end
try, isequal(0.1 + 0.2, 0.3), catch err, disp(err.message); end
try, isequal('a', 'A'), catch err, disp(err.message); end
try, isequaln(NaN, NaN), catch err, disp(err.message); end
try, isequal(1), catch err, disp(err.message); end
try, isequal(), catch err, disp(err.message); end
try, isequal({NaN}, {NaN}), catch err, disp(err.message); end
try, isequal(struct('a', {1, 2}), struct('a', {1, 2})), catch err, disp(err.message); end
try, isequal("abc", 'abc'), catch err, disp(err.message); end
try, isequal(zeros(1, 0), zeros(0, 1)), catch err, disp(err.message); end
try, isequal(eye(2), [1 0; 0 1]), catch err, disp(err.message); end
try, isequal(uint8(200), int16(200)), catch err, disp(err.message); end
printf("done\n");
