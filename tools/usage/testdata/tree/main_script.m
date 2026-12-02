% script using functions from the tree and from outside
x = zeros(1, 3);
y = twice(x) + frobnicate(x);
hold on
f = @(t) t + wobble(t) + x;
g = @frobnicate;
printf("%d\n", numel(y));
for k = 1:3
  y(k) = k;
end
z = geo.area(1, 2);
