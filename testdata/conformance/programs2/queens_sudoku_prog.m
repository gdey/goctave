% n-queens solution counts and a sudoku validity checker
1;
function n = count_queens(sz, row, cols, d1, d2)
  if row > sz
    n = 1;
    return;
  end
  n = 0;
  for c = 1:sz
    a = row + c; b = row - c + sz;
    if !cols(c) && !d1(a) && !d2(b)
      cols(c) = true; d1(a) = true; d2(b) = true;
      n += count_queens(sz, row + 1, cols, d1, d2);
      cols(c) = false; d1(a) = false; d2(b) = false;
    end
  end
end
function ok = sudoku_valid(g)
  ok = true;
  for k = 1:9
    r = g(k, :); c = g(:, k)';
    br = 3 * floor((k - 1) / 3) + (1:3);
    bc = 3 * mod(k - 1, 3) + (1:3);
    b = reshape(g(br, bc), 1, 9);
    if !isequal(sort(r), 1:9) || !isequal(sort(c), 1:9) || !isequal(sort(b), 1:9)
      ok = false;
      return;
    end
  end
end
for sz = 4:7
  printf("%d-queens: %d solutions\n", sz, count_queens(sz, 1, false(1, sz), false(1, 2 * sz), false(1, 2 * sz)));
end
counts = arrayfun(@(sz) count_queens(sz, 1, false(1, sz), false(1, 2 * sz), false(1, 2 * sz)), 1:6)
base = [1 2 3 4 5 6 7 8 9];
shifts = [0 3 6 1 4 7 2 5 8];
grid = zeros(9);
for r = 1:9
  grid(r, :) = circshift(base, -shifts(r));
end
grid
valid = sudoku_valid(grid)
bad = grid;
bad(1, [1 2]) = bad(1, [2 1]);
valid_after_swap = sudoku_valid(bad)
swapped_rows = grid([2 1 3:9], :);
valid_rows_swapped = sudoku_valid(swapped_rows)
band_swap = grid([4:6 1:3 7:9], :);
valid_band_swap = sudoku_valid(band_swap)
row_sums = sum(grid, 2)'
magic_like = all(sum(grid) == 45)
board = repmat('.', 4, 4);
sol = [2 4 1 3];
board(sub2ind([4 4], 1:4, sol)) = 'Q'
attacks = 0;
for i = 1:4
  for j = i+1:4
    attacks += abs(sol(i) - sol(j)) == j - i;
  end
end
attacks
printf("done\n");
