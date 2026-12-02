1;
% functions calling each other, including mutual recursion
function r = is_even(n)
  if n == 0
    r = true;
  else
    r = is_odd(n - 1);
  end
end
function r = is_odd(n)
  if n == 0
    r = false;
  else
    r = is_even(n - 1);
  end
end
function r = square(x)
  r = x * x;
end
function r = sum_squares(a, b)
  r = square(a) + square(b);
end
function r = hyp(a, b)
  r = sqrt(sum_squares(a, b));
end
printf("%d %d\n", is_even(10), is_even(7));
printf("%d %d\n", is_odd(10), is_odd(7));
printf("%d\n", hyp(3, 4));
printf("%d\n", square(square(square(2))));
printf("%d\n", sum_squares(square(2), hyp(6, 8)));
