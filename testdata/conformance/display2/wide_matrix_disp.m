% wide matrices split into column chunks
A = reshape(1:60, 3, 20)
B = reshape(1:44, 2, 22) / 2
C = [1:18; -(1:18)]
D = magic(4) * 1e6
printf("done\n");
