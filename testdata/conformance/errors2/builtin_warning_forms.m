% operations that do or do not warn
a = int8(5) / int8(0)
b = 1 / 0
c = sqrt(-1)
d = [1 2 3] + [1; 2]
f = ['a' 66]
g = [65 'b']
h = log(0)
k = 0 / 0
m = int8(100) + int8(100)
n = uint8(3) - uint8(5)
p = str2num('1+')
q = str2double('abc')
r = 1:0
x = [1 2 3];
x(5) = 9
lastwarn('');
y = [1 2; 2 4] \ [1; 2];
printf("%d\n", all(isfinite(y)));
[msg, id] = lastwarn()
lastwarn('');
z = inv([1 2; 2 4])
[msg, id] = lastwarn()
lastwarn('');
w = [1 2; 3 4] / [1 2; 2 4];
[msg, id] = lastwarn()
t = det([1 2; 2 4])
u = rank([1 2; 2 4])
[zi, rc] = inv([1 2; 2 4])
printf("done\n");
