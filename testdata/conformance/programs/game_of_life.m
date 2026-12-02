1;
% Conway's game of life on a small bounded grid
function show(g)
  chars = ".#";
  for r = 1:rows(g)
    printf("%s\n", chars(g(r, :) + 1));
  end
end
function g2 = step(g)
  [n, m] = size(g);
  g2 = zeros(n, m);
  for r = 1:n
    for c = 1:m
      rr = max(r - 1, 1):min(r + 1, n);
      cc = max(c - 1, 1):min(c + 1, m);
      neighbours = sum(sum(g(rr, cc))) - g(r, c);
      if g(r, c) && (neighbours == 2 || neighbours == 3)
        g2(r, c) = 1;
      elseif !g(r, c) && neighbours == 3
        g2(r, c) = 1;
      end
    end
  end
end
g = zeros(6, 6);
g(1, 2) = 1; g(2, 3) = 1; g(3, 1:3) = 1;
for gen = 0:3
  printf("generation %d (alive %d)\n", gen, sum(g(:)));
  show(g);
  g = step(g);
end
b = zeros(5, 5);
b(3, 2:4) = 1;
b = step(b);
show(b);
printf("%d\n", isequal(step(b), [0 0 0 0 0; 0 0 0 0 0; 0 1 1 1 0; 0 0 0 0 0; 0 0 0 0 0]));
