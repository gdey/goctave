% permutation matrices and ops that keep or lose special matrix kinds
A = eye(3)(:, [2 1 3])
B = eye(3)([3 1 2], :)
C = inv(eye(2))
D = eye(2) + 1
E = eye(2) + eye(2)
F = eye(2) * eye(2)
G = eye(2)'
H = eye(2) .* 3
K = full(eye(2))
L = eye(2)(1, :)
M = eye(2) == 1
N = eye(2) - eye(2)
P = abs(eye(2))
Q = eye(2)(:, :)
R = [eye(2)]
S = eye(2) .^ 2
T = eye(3)(:, [2 1 3]) * [1; 2; 3]
U = inv(diag([2 4]))
V = diag([2 4]) \ [2; 4]
W = eye(2)(:)
X = double(eye(2))
printf("done\n");
