% end inside ranges and nested index expressions
x = 10:10:100;
a = x(end)
b = x(end-1)
c = x(end:-1:end-2)
d = x(1:end/2)
f = x(end/2+1:end)
g = x([1 end])
h = x(end:end)
k = x(max(1, end-20):end)(1)
A = magic(4);
m = A(end, end)
n = A(end, :)
p = A(:, end)'
q = A(end)
r = A(end-1:end, 1)
s = A(end, [1 end])
c2 = {1, [5 6 7], 'xyz'};
t = c2{end}
u = c2{end-1}(end)
v = c2{2}(end:-1:1)
w = numel(c2(2:end))
try, y = x(end+1), catch err, disp(err.message); end
try, z = x(end)(end), catch err, disp(err.message); end
try, x(end/3), catch err, disp(err.message); end
try, x(round(end/3)), catch err, disp(err.message); end
try, x(end:end+1), catch err, disp(err.message); end
try, A(end+1, 1), catch err, disp(err.message); end
try, A(end, end, end), catch err, disp(err.message); end
try, x(ceil(end/2)), catch err, disp(err.message); end
try, x(numel(x):end), catch err, disp(err.message); end
try, x(end) += 1; catch err, disp(err.message); end
try, x(end), catch err, disp(err.message); end
try, x(end+1) = 0; catch err, disp(err.message); end
try, numel(x), catch err, disp(err.message); end
try, c2{end}(end), catch err, disp(err.message); end
try, c2{end+1} = 1; catch err, disp(err.message); end
try, numel(c2), catch err, disp(err.message); end
try, 'hello'(end), catch err, disp(err.message); end
try, x(find(x > 50, 1):end), catch err, disp(err.message); end
try, x(end - (0:2)), catch err, disp(err.message); end
printf("done\n");
