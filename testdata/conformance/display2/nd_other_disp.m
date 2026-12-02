% N-d int, logical, char, single and complex arrays
A = int8(reshape(1:8, 2, 2, 2))
B = reshape(1:8, 2, 2, 2) > 4
C = reshape('abcdefgh', 2, 2, 2)
D = single(reshape(1:8, 2, 2, 2)) / 2
E = reshape((1:8) * 1i, 2, 2, 2)
F = uint16(reshape([100 2 3 4000], 1, 2, 2))
printf("done\n");
