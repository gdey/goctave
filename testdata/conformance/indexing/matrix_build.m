% growing matrices by concatenation
M = [];
for k = 1:3
  M = [M; k, k^2];
end
disp(M);
printf("%d %d\n", size(M));
N = [];
for k = 1:3
  N = [N, [k; -k]];
end
disp(N);
P = zeros(2, 3);
for r = 1:2
  for c = 1:3
    P(r, c) = 10 * r + c;
  end
end
disp(P);
Q = [];
Q(end + 1, :) = [1 2];
Q(end + 1, :) = [3 4];
disp(Q);
row = [];
for k = 5:-1:1
  if mod(k, 2)
    row = [row k];
  end
end
disp(row);
T = [M, M(:, 1) + M(:, 2)];
disp(T);
