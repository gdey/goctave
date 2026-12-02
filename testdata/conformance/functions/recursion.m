1;
% recursive functions
function r = fact(n)
  if n <= 1
    r = 1;
  else
    r = n * fact(n - 1);
  end
end
function r = fib(n)
  if n < 2
    r = n;
  else
    r = fib(n - 1) + fib(n - 2);
  end
end
function r = hanoi(n)
  if n == 0
    r = 0;
  else
    r = 2 * hanoi(n - 1) + 1;
  end
end
function r = ack(m, n)
  if m == 0
    r = n + 1;
  elseif n == 0
    r = ack(m - 1, 1);
  else
    r = ack(m - 1, ack(m, n - 1));
  end
end
function r = sum_digits(n)
  if n < 10
    r = n;
  else
    r = mod(n, 10) + sum_digits(floor(n / 10));
  end
end
function r = power_set_size(v)
  if isempty(v)
    r = 1;
  else
    r = 2 * power_set_size(v(2:end));
  end
end
printf("%d\n", fact(10));
printf("%d\n", fib(15));
printf("%d\n", hanoi(5));
printf("%d\n", ack(2, 3));
printf("%d\n", sum_digits(98765));
printf("%d\n", power_set_size([1 2 3 4]));
printf("%d ", arrayfun(@fib, 0:10));
printf("\n");
