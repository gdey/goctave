% display of empty strings, cells and structs
a = ''
b = ""
c = {}
d = cell(0, 3)
f = cell(3, 0)
g = struct('a', {})
h = repmat(struct('a', 1), 0, 0)
k = zeros(0, 3)(:, 1)
m = char(zeros(0, 5))
n = char(zeros(3, 0))
p = cell(1, 0)
q = struct()
r = {[]}
s = {''}
t = {{}}
printf("done\n");
