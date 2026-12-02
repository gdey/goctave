% N-d cell arrays and struct arrays
A = cell(2, 2, 2)
B = reshape({1, 'a', [1 2], {}, true, 2.5, int8(1), @sin}, 2, 2, 2)
C = cell(1, 1, 2)
s = repmat(struct('a', 1), 2, 2, 2)
size(s)
t = cell(2, 0, 2)
printf("done\n");
