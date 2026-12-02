1;
% rotating a matrix and walking it in spiral order
function R = rotate_cw(A)
  [n, m] = size(A);
  R = zeros(m, n);
  for r = 1:n
    for c = 1:m
      R(c, n - r + 1) = A(r, c);
    end
  end
end
function out = spiral(A)
  out = [];
  while !isempty(A)
    out = [out, A(1, :)];
    A(1, :) = [];
    A = rot90(A);
  end
end
A = [1 2 3; 4 5 6];
R = rotate_cw(A);
disp(R);
printf("%d\n", isequal(R, rot90(A, -1)));
printf("%d\n", isequal(rotate_cw(rotate_cw(rotate_cw(rotate_cw(A)))), A));
M = reshape(1:12, 4, 3)';
disp(M);
printf("%d ", spiral(M)); printf("\n");
disp(M');
disp(fliplr(M));
printf("%d %d\n", trace(M(:, 1:3)), sum(diag(fliplr(M(:, 1:3)))));
