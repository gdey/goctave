% format long for matrices and ranges
format long
A = [pi e]
B = [1/3; 2/3]
C = [1 2; 3 4]
D = [1.5 2.5]
E = [1e5 pi]
F = [1e-5 pi]
G = 0:0.25:1
H = [pi NaN Inf]
K = [1e10 pi]
L = (1:3) / 7
format short
A
printf("done\n");
