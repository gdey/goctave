1;
% map / filter / reduce written with handles
function r = my_map(f, v)
  r = zeros(size(v));
  for k = 1:numel(v)
    r(k) = f(v(k));
  end
end
function r = my_filter(pred, v)
  r = [];
  for x = v
    if pred(x)
      r(end + 1) = x;
    end
  end
end
function acc = my_reduce(f, v, acc)
  for x = v
    acc = f(acc, x);
  end
end
v = 1:6;
disp(my_map(@(x) x * x, v));
disp(my_filter(@(x) mod(x, 2) == 0, v));
printf("%d\n", my_reduce(@(a, b) a + b, v, 0));
printf("%d\n", my_reduce(@(a, b) a * b, v, 1));
printf("%d\n", my_reduce(@max, [3 9 2 7], -Inf));
evens_squared = my_map(@(x) x^2, my_filter(@(x) !mod(x, 2), v));
disp(evens_squared);
pipeline = {@(x) x + 1, @(x) x * 2, @(x) x - 3};
val = 5;
for k = 1:numel(pipeline)
  val = pipeline{k}(val);
end
printf("%d\n", val);
