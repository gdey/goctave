% NaN and Inf mixed with non-integer entries
A = [1.5 NaN 3]
B = [1.5 Inf]
C = [0.5 -Inf]
D = [NaN 0.001]
E = [Inf 1e-5]
F = [1.5 NaN; Inf 4.25]
G = [1e5+0.5 NaN]
H = [NaN; 1.5; -2.5]
K = [Inf 100.5 -0.25]
L = 1 ./ [0 1 2]
M = [0 1] ./ [0 0]
N = -1 ./ [0 4]
printf("done\n");
