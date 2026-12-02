# Gaussian elimination with partial pivoting, written out by hand.
A = [ 2  1 -1
     -3 -1  2
     -2  1  2 ];
b = [8; -11; -3];
n = rows(A);
Ab = [A, b];
for k = 1:n-1
  [~, p] = max(abs(Ab(k:n, k)));
  p += k - 1;
  if p != k
    Ab([k p], :) = Ab([p k], :);
  endif
  for i = k+1:n
    m = Ab(i, k) / Ab(k, k);
    Ab(i, k:end) -= m * Ab(k, k:end);
  endfor
endfor
x = zeros(n, 1);
for i = n:-1:1
  x(i) = (Ab(i, end) - Ab(i, i+1:n) * x(i+1:n)) / Ab(i, i);
endfor
disp(x')
residual = norm(A*x - b)
printf("solution: [%g %g %g]\n", x);
