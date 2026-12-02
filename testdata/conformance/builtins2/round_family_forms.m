% round, fix, floor, ceil on negatives, halves and int classes
x = [-2.5 -1.5 -0.5 0.5 1.5 2.5];
a = round(x)
b = fix(x)
c = floor(x)
d = ceil(x)
y = [-2.7 -2.2 2.2 2.7];
f = round(y)
g = fix(y)
h = floor(y)
k = ceil(y)
m = round(-0.4)
n = ceil(-0.4)
p = round(0.49999999999999994)
q = round(2.5 + 3.5i)
r = floor(-2.5 - 3.5i)
s = fix([Inf -Inf NaN])
t = round(1e15 + 0.5)
try, u = round(int8([1 -2 3])), catch err, disp(err.message); end
try, class(round(int8(5))), catch err, disp(err.message); end
try, v = floor(int16(-7)), catch err, disp(err.message); end
try, w = ceil(uint8(200)), catch err, disp(err.message); end
try, fix(int32(5)), catch err, disp(err.message); end
try, round(true), catch err, disp(err.message); end
try, class(round(true)), catch err, disp(err.message); end
try, round('a'), catch err, disp(err.message); end
try, floor('a' + 0.5), catch err, disp(err.message); end
try, round(single(2.5)), catch err, disp(err.message); end
try, class(floor(single(2.5))), catch err, disp(err.message); end
try, round(2.567, 2), catch err, disp(err.message); end
try, round({1}), catch err, disp(err.message); end
try, floor(-0), catch err, disp(err.message); end
try, ceil(-0.5), catch err, disp(err.message); end
try, 1 / ceil(-0.5), catch err, disp(err.message); end
try, fix(-0.5), catch err, disp(err.message); end
try, round(-0.5), catch err, disp(err.message); end
try, floor(log10([1 9 10 99 100 1000 0.5 0.01])), catch err, disp(err.message); end
printf("done\n");
