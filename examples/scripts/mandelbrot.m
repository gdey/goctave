% Mandelbrot set on a small grid, drawn with imagesc
nx = 120;
ny = 80;
max_iter = 40;
x = linspace(-2.2, 0.8, nx);
y = linspace(-1.1, 1.1, ny);
[X, Y] = meshgrid(x, y);
C = X + 1i * Y;
Z = zeros(size(C));
count = zeros(size(C));

for k = 1:max_iter
  Z = Z .^ 2 + C;
  inside = abs(Z) <= 2;
  count(inside) = count(inside) + 1;
  Z(!inside) = 2;       % keep escaped points from overflowing
end

figure;
imagesc(x, y, count);
colorbar;
axis equal
title('Mandelbrot set (escape-time iterations)');
xlabel('Re(c)');
ylabel('Im(c)');

in_set = sum(count(:) == max_iter);
area = in_set / numel(count) * (x(end) - x(1)) * (y(end) - y(1));
printf("Grid: %d x %d points, %d iterations\n", nx, ny, max_iter);
printf("Points that never escaped: %d\n", in_set);
printf("Estimated area of the set: %.3f (true value is about 1.507)\n", area);
