1;
% count the solutions of the n-queens problem by backtracking
function count = place(row, n, cols)
  if row > n
    count = 1;
    return;
  end
  count = 0;
  for c = 1:n
    ok = true;
    for r = 1:row - 1
      if cols(r) == c || abs(cols(r) - c) == row - r
        ok = false;
        break;
      end
    end
    if ok
      cols(row) = c;
      count += place(row + 1, n, cols);
    end
  end
end
for n = 1:6
  printf("n=%d solutions=%d\n", n, place(1, n, zeros(1, n)));
end
