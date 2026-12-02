% power iteration and deflation for a symmetric matrix (rounded output)
1;
function [lambda, v, iters] = power_method(A, tol, maxit)
  n = rows(A);
  v = ones(n, 1) / sqrt(n);
  lambda = 0;
  for iters = 1:maxit
    w = A * v;
    new_lambda = v' * w;
    v = w / norm(w);
    if abs(new_lambda - lambda) < tol
      lambda = new_lambda;
      return;
    end
    lambda = new_lambda;
  end
end
A = [2 1 0; 1 3 1; 0 1 4];
[l1, v1, it1] = power_method(A, 1e-12, 500);
printf("dominant eigenvalue: %.6f\n", l1);
printf("converged within 500 iterations: %d\n", it1 < 500);
printf("residual small: %d\n", norm(A * v1 - l1 * v1) < 1e-5);
v1 = v1 * sign(v1(1));
printf("eigenvector: %.4f %.4f %.4f\n", v1);
A2 = A - l1 * (v1 * v1');
[l2, v2, it2] = power_method(A2, 1e-12, 2000);
printf("second eigenvalue: %.6f\n", l2);
l3 = trace(A) - l1 - l2;
printf("third eigenvalue from trace: %.6f\n", l3);
printf("product vs det: %.4f %.4f\n", l1 * l2 * l3, det(A));
history = zeros(1, 5);
v = [1; 0; 0];
for k = 1:5
  w = A * v;
  history(k) = v' * w;
  v = w / norm(w);
end
printf("%.5f ", history); printf("\n");
increasing = all(diff(history) > 0)
orth = abs(v1' * v2) < 1e-4
printf("done\n");
