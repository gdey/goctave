% N-d double arrays
A = reshape(1:8, 2, 2, 2)
B = reshape((1:8) / 2, 2, 2, 2)
C = zeros(2, 1, 2)
D = ones(1, 2, 3)
E = reshape(1:4, 1, 1, 4)
F = cat(3, [1 2], [3 4])
G = reshape([1 -2 3.5 NaN], 1, 2, 2)
H = reshape(1:16, 2, 2, 2, 2);
size(H)
H(:, :, 2, 2)
printf("done\n");
