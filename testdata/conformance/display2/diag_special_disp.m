% diagonal matrices have a special display
A = eye(3)
B = eye(2) * 5
C = diag([1 2 3])
D = eye(2, 3)
E = eye(3, 2)
F = eye(2) * 2.5
G = diag([1.5 2.5])
H = -eye(2)
K = eye(2) / 4
L = diag([1 2 3]) * diag([4 5 6])
M = eye(1)
N = eye(0)
P = diag([1 2], 1)
Q = diag([1e5 1])
printf("done\n");
