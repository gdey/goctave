% Mandelbrot ASCII art on a small grid and Game of Life gliders
1;
function g = life_step(g)
  [r, c] = size(g);
  n = zeros(r, c);
  for dr = -1:1
    for dc = -1:1
      if dr == 0 && dc == 0, continue; end
      n += circshift(g, [dr dc]);
    end
  end
  g = (g & (n == 2 | n == 3)) | (!g & n == 3);
end
function show_grid(g)
  chars = '.#';
  for r = 1:rows(g)
    printf("%s\n", chars(g(r, :) + 1));
  end
end
re = linspace(-2, 0.6, 40);
im = linspace(-1, 1, 15);
[C_re, C_im] = meshgrid(re, im);
C = C_re + 1i * C_im;
Z = zeros(size(C));
iters = zeros(size(C));
for k = 1:30
  active = abs(Z) <= 2;
  Z(active) = Z(active) .* Z(active) + C(active);
  iters(active) += 1;
end
palette = ' .:-=+*#%@';
level = min(floor(iters / 3), 9) + 1;
art = palette(level);
for r = 1:rows(art)
  printf("%s\n", art(r, :));
end
inside = nnz(iters == 30)
size(art)
class(art)
g = false(6, 6);
g(1, 2) = true; g(2, 3) = true; g(3, 1:3) = true;
show_grid(g);
for gen = 1:4
  g = life_step(g);
end
printf("after 4 generations:\n");
show_grid(g);
alive = nnz(g)
[rr, cc] = find(g);
bbox = [min(rr) min(cc) max(rr) max(cc)]
blinker = false(5);
blinker(3, 2:4) = true;
b1 = life_step(blinker);
b2 = life_step(b1);
period_two = isequal(b2, blinker) && !isequal(b1, blinker)
block = false(4);
block(2:3, 2:3) = true;
still_life = isequal(life_step(block), block)
class(life_step(block))
printf("done\n");
