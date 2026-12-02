% range edge cases: empty, negative zero, NaN/Inf bounds
a = 1:0
b = size(1:0)
c = size(0:-1)
d = size(5:1)
f = size(1:-1:5)
g = 0:0
h = -0:0
k = 1 ./ (-0:0)
m = 1 ./ (0:-1:-0)
n = size(zeros(1, 0))
p = isempty(3:2)
try, q = 1:0:5, catch err, disp(err.message); end
try, r = size(1:0:5), catch err, disp(err.message); end
try, s = 1:NaN, catch err, disp(err.message); end
try, t = NaN:5, catch err, disp(err.message); end
try, u = 1:NaN:5, catch err, disp(err.message); end
try, v = size(1:Inf), catch err, disp(err.message); end
try, w = -Inf:0, catch err, disp(err.message); end
try, x = 1:Inf:5, catch err, disp(err.message); end
try, y = 1:-Inf:5, catch err, disp(err.message); end
try, z = Inf:Inf, catch err, disp(err.message); end
try, 5:Inf:1, catch err, disp(err.message); end
try, (1:3)(:, end:-1:1), catch err, disp(err.message); end
try, numel(1:1e6), catch err, disp(err.message); end
try, sum(1:1e6), catch err, disp(err.message); end
try, 1:2.9, catch err, disp(err.message); end
try, 1.9:3, catch err, disp(err.message); end
try, 0.5:0.5, catch err, disp(err.message); end
try, 1:[], catch err, disp(err.message); end
try, []:3, catch err, disp(err.message); end
try, size([]:3), catch err, disp(err.message); end
try, 1:[2 3], catch err, disp(err.message); end
try, [1 2]:3, catch err, disp(err.message); end
try, (1:3):(4:5), catch err, disp(err.message); end
try, 1:3:2, catch err, disp(err.message); end
try, 3:-1:3, catch err, disp(err.message); end
try, class(1:3), catch err, disp(err.message); end
try, class(single(1):3), catch err, disp(err.message); end
try, class(1:single(3)), catch err, disp(err.message); end
try, class(int8(1):3), catch err, disp(err.message); end
try, class('a':'c'), catch err, disp(err.message); end
try, class(true:2), catch err, disp(err.message); end
printf("done\n");
