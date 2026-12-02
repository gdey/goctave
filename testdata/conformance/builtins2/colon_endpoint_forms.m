% colon ranges: endpoints, counts, non-integer and negative steps
a = 0:0.1:0.3
numel(0:0.1:1)
numel(0:0.1:0.3)
numel(0:0.01:1)
numel(1:0.2:2)
b = 10:-3:0
c = 1:0.5:3
d = 5:1
size(5:1)
size(1:0)
size(zeros(1, 0))
f = 1:1:1
g = 0:-1
h = 1.5:4
k = -1.5:1.5
m = 3:-0.5:1
n = colon(1, 4)
p = colon(1, 2, 7)
try, q = 1:0:5, catch err, disp(err.message); end
try, r = 1:Inf, catch err, disp(err.message); end
try, s = 1:NaN, catch err, disp(err.message); end
try, t = NaN:3, catch err, disp(err.message); end
try, u = 1:[3 4], catch err, disp(err.message); end
try, v = (1:3):5, catch err, disp(err.message); end
try, w = 1:'c', catch err, disp(err.message); end
try, x = 1:2:int8(6), catch err, disp(err.message); end
try, y = 0.1:0.1:0.5, catch err, disp(err.message); end
try, (0:0.1:0.5)(4) == 0.3, catch err, disp(err.message); end
try, 0.1 * 3 == 0.3, catch err, disp(err.message); end
try, z = 1e15:1e15 + 3, catch err, disp(err.message); end
printf("done\n");
