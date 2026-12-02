% assorted matrix utilities written by hand and checked against built-ins
1;
function T = my_transpose(A)
  [r, c] = size(A);
  T = zeros(c, r);
  for i = 1:r
    for j = 1:c
      T(j, i) = A(i, j);
    end
  end
end
function C = my_matmul(A, B)
  C = zeros(rows(A), columns(B));
  for i = 1:rows(A)
    for j = 1:columns(B)
      C(i, j) = sum(A(i, :) .* B(:, j)');
    end
  end
end
function d = my_det(A)
  n = rows(A);
  if n == 1
    d = A;
    return;
  end
  d = 0;
  for j = 1:n
    minor = A(2:end, [1:j-1, j+1:n]);
    d += (-1)^(1 + j) * A(1, j) * my_det(minor);
  end
end
function S = spiral(n)
  S = zeros(n);
  r = 1; c = 1; dr = 0; dc = 1;
  for k = 1:n * n
    S(r, c) = k;
    nr = r + dr; nc = c + dc;
    if nr < 1 || nr > n || nc < 1 || nc > n || S(nr, nc) != 0
      t = dr; dr = dc; dc = -t;
      nr = r + dr; nc = c + dc;
    end
    r = nr; c = nc;
  end
end
A = [1 2 3; 4 5 6];
B = [7 8; 9 10; 11 12];
T = my_transpose(A)
isequal(T, A')
C = my_matmul(A, B)
isequal(C, A * B)
d3 = my_det([2 0 1; 1 3 2; 1 1 1])
d4 = my_det(magic(4))
d_id = my_det(eye(3) * 2)
S = spiral(4)
S5 = spiral(5);
S5(3, 3)
diag_sum = trace(S5) + trace(fliplr(S5)) - S5(3, 3)
R = rot90(A)
R2 = flipud(A')
isequal(R, R2)
sym = A' * A
issymmetric(sym)
anti = [0 1; -1 0];
anti^2
anti^4
up = triu(magic(4));
low = tril(magic(4), -1);
isequal(up + low, magic(4))
border = ones(4);
border(2:3, 2:3) = 0
checker = mod((1:4)' + (1:4), 2)
identity_from_kron = kron(eye(2), ones(2))
blocks = [ones(2), zeros(2); zeros(2), 2 * ones(2)]
row_norm = bsxfun(@rdivide, [1 1 2; 2 2 4], sum([1 1 2; 2 2 4], 2))
cum = cumsum(cumsum(ones(3), 1), 2)
printf("done\n");
