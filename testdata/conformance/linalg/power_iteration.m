% iterative linear algebra
P = [0.9 0.1; 0.5 0.5];
v = [1 0];
for k = 1:100
  v = v * P;
end
printf("%.4f %.4f\n", v);
B = [2 1; 1 2];
w = [1; 0];
for k = 1:50
  w = B * w;
  w = w / norm(w);
end
printf("%.4f\n", w' * B * w);
printf("%.4f %.4f\n", abs(w));
x = [0; 0];
A = [4 1; 2 3];
b = [1; 2];
for k = 1:60
  x = [(b(1) - A(1, 2) * x(2)) / A(1, 1); (b(2) - A(2, 1) * x(1)) / A(2, 2)];
end
printf("%.4f %.4f\n", x);
printf("%d\n", norm(A * x - b) < 1e-8);
