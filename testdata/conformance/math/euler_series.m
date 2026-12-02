% simple numerical schemes
y = 1; h = 0.1;
for k = 1:10
  y = y + h * (-y);
end
printf("%.6f %.6f %.4f\n", y, exp(-1), exp(-1) - y);
A = [0 1; 0 0];
E = eye(2);
T = eye(2);
for k = 1:10
  T = T * A / k;
  E = E + T;
end
disp(E);
B = [1 0; 0 2];
E = eye(2);
T = eye(2);
for k = 1:25
  T = T * B / k;
  E = E + T;
end
printf("%.4f %.4f %d %d\n", E(1, 1), E(2, 2), E(1, 2), E(2, 1));
p = 10;
for k = 1:5
  p = p + 0.5 * p * (1 - p / 100);
  printf("%.2f ", p);
end
printf("\n");
