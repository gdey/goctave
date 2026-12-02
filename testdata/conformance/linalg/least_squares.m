% least-squares line fit three ways
x = [0 1 2 3 4]';
y = 2 * x + 1 + [0.1 -0.1 0.2 -0.2 0]';
A = [x ones(5, 1)];
c = A \ y;
printf("%.4f %.4f\n", c);
c2 = (A' * A) \ (A' * y);
printf("%.4f %.4f\n", c2);
p = polyfit(x, y, 1);
printf("%.4f %.4f\n", p);
r = y - A * c;
printf("%d\n", abs(sum(r)) < 1e-10);
printf("%d\n", norm(A' * r) < 1e-10);
c3 = pinv(A) * y;
printf("%d\n", norm(c - c3) < 1e-10);
printf("%.4f\n", sum(r .^ 2));
