% matrix exponentiation by squaring with integers; Pascal triangle mod 2
1;
function R = mat_pow(M, n)
  R = eye(rows(M));
  while n > 0
    if mod(n, 2) == 1
      R = R * M;
    end
    M = M * M;
    n = floor(n / 2);
  end
end
F = [1 1; 1 0];
F10 = mat_pow(F, 10)
F30 = mat_pow(F, 30)
isequal(F30, F^30)
fib_50 = mat_pow(F, 50)(1, 2);
printf("%d\n", fib_50);
I = mat_pow(F, 0)
A = [1 1 0; 0 1 1; 0 0 1];
A5 = mat_pow(A, 5)
paths = mat_pow([0 1 1; 1 0 1; 1 1 0], 4)
trace(paths)
P = int64([2 0; 0 3]);
try, P40 = P^40, catch err, disp(err.message); end
n = 16;
T = zeros(n);
T(:, 1) = 1;
for r = 2:n
  for c = 2:r
    T(r, c) = mod(T(r-1, c-1) + T(r-1, c), 2);
  end
end
pic = repmat(' ', n, 2 * n);
for r = 1:n
  for c = 1:r
    if T(r, c)
      pic(r, n - r + 2 * c) = '*';
    end
  end
end
for r = 1:n
  printf("%s\n", deblank(pic(r, :)));
end
odd_counts = sum(T, 2)'
all(odd_counts == 2 .^ arrayfun(@(k) sum(dec2bin(k) == '1'), 0:n-1))
row6 = arrayfun(@(k) nchoosek(6, k), 0:6)
pascal_matrix = pascal(5)
isequal(pascal_matrix(5, :), cumsum(pascal_matrix(4, :)))
printf("done\n");
