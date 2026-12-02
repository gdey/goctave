% growth by assignment pads with class-specific fill values
d = [1 2]; d(5) = 9
ch = 'ab'; ch(5) = 'z';
double(ch)
c = {1}; c{4} = 'x'
s = struct('a', 1); s(3).a = 5;
size(s)
s(2)
isempty(s(2).a)
b = true; b(4) = true
class(b)
k = int8(1); k(4) = 7
class(k)
sg = single(1); sg(3) = 2
class(sg)
m = [1 2; 3 4]; m(3, 4) = 9
col = [1; 2]; col(4) = 5
row = [1 2]; row(2, 3) = 5
e = []; e(2, 3) = 1
e2 = []; e2(3) = 1
e3 = zeros(1, 0); e3(3) = 1
e4 = zeros(0, 1); e4(3) = 1
sc = 5; sc(2, 2) = 1
z = 1 + 2i; z(3) = 1
cc = {}; cc{2, 2} = 1
u = uint8(200); u(3) = 300
ch2 = ['ab'; 'cd']; ch2(3, 3) = 'x';
double(ch2)
st = 'a'; st(3) = 66;
class(st), double(st)
n = [1 2]; n(4) = 'a'
class(n)
n2 = [1 2]; n2(4) = true
class(n2)
n3 = [1 2]; n3(4) = int8(5)
class(n3)
n4 = true(1, 2); n4(4) = 5
class(n4)
n5 = int8([1 2]); n5(4) = 2.7
class(n5)
n6 = [1 2]; n6(3) = single(1.5);
class(n6)
n7 = [1 2]; n7(3) = 1i
try, n8 = 'ab'; n8(4) = 1.5; double(n8), catch err, disp(err.message); end
try, n9 = {1}; n9(3) = 5, catch err, disp(err.message); end
try, n10 = [1 2]; n10(3) = {5}, catch err, disp(err.message); end
try, n11 = [1 2]; n11{3} = 5, catch err, disp(err.message); end
printf("done\n");
