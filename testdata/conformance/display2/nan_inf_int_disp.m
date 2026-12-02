% NaN and Inf mixed with integer-valued entries
A = [1 NaN 3]
B = [1 Inf 3]
C = [1 -Inf 3]
D = [NaN NaN]
E = [Inf -Inf]
F = [1 NaN; Inf 4]
G = [100 NaN; -Inf 4]
H = [NaN; 1; 2]
K = [Inf; 1; 2]
L = [1e10 NaN]
M = [NaN Inf -Inf 0]
N = [-1 NaN]
printf("done\n");
