% Gaussian elimination with partial pivoting, printing each step
1;
function show_matrix(label, M)
  printf("%s\n", label);
  for r = 1:rows(M)
    printf("  %9.4f", M(r, :));
    printf("\n");
  end
end
function x = back_substitute(U, c)
  n = numel(c);
  x = zeros(n, 1);
  for r = n:-1:1
    x(r) = (c(r) - U(r, r+1:n) * x(r+1:n)) / U(r, r);
  end
end
A = [2 1 -1; -3 -1 2; -2 1 2];
b = [8; -11; -3];
n = rows(A);
M = [A b];
show_matrix('augmented:', M);
swaps = 0;
for col = 1:n-1
  [pivval, rel] = max(abs(M(col:n, col)));
  piv = rel + col - 1;
  if piv != col
    M([col piv], :) = M([piv col], :);
    swaps++;
    printf("swap rows %d and %d\n", col, piv);
  end
  for r = col+1:n
    factor = M(r, col) / M(col, col);
    M(r, :) -= factor * M(col, :);
    printf("row %d -= %.4f * row %d\n", r, factor, col);
  end
  show_matrix(sprintf('after column %d:', col), M);
end
x = back_substitute(M(:, 1:n), M(:, end));
printf("solution: %.6f %.6f %.6f\n", x);
residual = max(abs(A * x - b));
printf("residual below 1e-10: %d\n", residual < 1e-10);
swaps
detA = prod(diag(M(:, 1:n))) * (-1)^swaps;
printf("determinant: %.6f\n", detA);
rounded = round(x')
isequal(rounded, [2 3 -1])
printf("done\n");
