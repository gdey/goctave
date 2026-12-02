% Lissajous figures: x = sin(a t + d), y = sin(b t)
t = linspace(0, 2 * pi, 1000);
ratios = [1 2; 3 2; 3 4; 5 4];
delta = pi / 2;

figure;
for k = 1:rows(ratios)
  a = ratios(k, 1);
  b = ratios(k, 2);
  subplot(2, 2, k);
  plot(sin(a * t + delta), sin(b * t), 'b-');
  axis equal
  axis([-1.2 1.2 -1.2 1.2]);
  grid on
  title(sprintf('a = %d, b = %d', a, b));
  printf("Figure %d: frequency ratio %d:%d, lobes %d x %d\n", k, a, b, a, b);
end
