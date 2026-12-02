% xor, not, and, or function forms
a = xor(true, false)
b = xor([1 1 0 0], [1 0 1 0])
c = xor(1, [0 1 2])
d = not([1 0 2])
f = not([])
g = and(1, 0)
h = or(1, 0)
k = and([1 1 0], [1 0 0])
m = or([1 1 0], [1 0 0])
n = !zeros(2, 2)
p = !ones(0, 3)
q = ~5
r = !'a'
s = !''
try, t = xor(1, 0, 1), catch err, disp(err.message); end
try, u = and(1, 1, 0), catch err, disp(err.message); end
try, v = or(0, 0, 1), catch err, disp(err.message); end
try, w = xor([1 0], [1 0 1]), catch err, disp(err.message); end
try, x = not(1, 2), catch err, disp(err.message); end
try, y = xor('a', 0), catch err, disp(err.message); end
try, z = xor(NaN, 1), catch err, disp(err.message); end
try, and(), catch err, disp(err.message); end
try, and(1), catch err, disp(err.message); end
try, xor(1), catch err, disp(err.message); end
try, !!5, catch err, disp(err.message); end
try, class(!5), catch err, disp(err.message); end
try, ~~[1 2 0], catch err, disp(err.message); end
printf("done\n");
