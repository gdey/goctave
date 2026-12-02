% cells holding handles, structs, bools, ints, ranges, complex
a = {@sin}
b = {@(x) x + 1}
c = {true, false}
d = {int8(5), uint16([1 2 3])}
f = {1:5}
g = {0:0.25:1}
h = {3 + 4i, [1+2i 3]}
k = {struct('a', 1)}
m = {struct('a', {1, 2})}
n = {single(2.5)}
p = {[true false; false true]}
q = {NaN, Inf, -Inf, NA}
r = {'a', 'bc'; 1, [1 2]}
s = {{1, 'x'}, struct('p', {{}})}
printf("done\n");
