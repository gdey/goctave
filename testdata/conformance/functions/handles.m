1;
% function handles to built-in and user functions
function r = apply_twice(f, x)
  r = f(f(x));
end
function r = triple(x)
  r = 3 * x;
end
function r = integrate(f, a, b, n)
  h = (b - a) / n;
  r = 0;
  for k = 0:n - 1
    r += f(a + (k + 0.5) * h) * h;
  end
end
f = @sin;
printf("%.4f\n", f(pi / 2));
printf("%d\n", apply_twice(@triple, 2));
printf("%d\n", apply_twice(@(x) x + 1, 0));
printf("%d\n", feval(@triple, 5));
printf("%d\n", feval("triple", 5));
printf("%d\n", feval(@max, [3 8 1]));
disp(func2str(@sin));
disp(func2str(@triple));
c = str2func("cos");
printf("%d\n", c(0));
g = str2func("@(x) x + 100");
printf("%d\n", g(1));
printf("%.4f\n", integrate(@(x) x .^ 2, 0, 3, 300));
printf("%d\n", is_function_handle(f));
ops = {@plus, @minus, @times};
for k = 1:numel(ops)
  printf("%d ", ops{k}(6, 3));
end
printf("\n");
h = @triple;
printf("%d\n", h(h(1)));
