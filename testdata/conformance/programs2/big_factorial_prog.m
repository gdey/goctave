% big factorials with digit arrays, compared against doubles
1;
function d = big_mul_small(d, m)
  carry = 0;
  for k = 1:numel(d)
    v = d(k) * m + carry;
    d(k) = mod(v, 10);
    carry = floor(v / 10);
  end
  while carry > 0
    d(end+1) = mod(carry, 10);
    carry = floor(carry / 10);
  end
end
function d = big_factorial(n)
  d = 1;
  for m = 2:n
    d = big_mul_small(d, m);
  end
end
function s = big_str(d)
  s = char(fliplr(d) + '0');
end
f10 = big_str(big_factorial(10))
f20 = big_str(big_factorial(20))
printf("%d\n", factorial(20));
f25 = big_str(big_factorial(25))
d30 = big_factorial(30);
f30 = big_str(d30)
ndigits_30 = numel(d30)
digit_sum_30 = sum(d30)
trailing_zeros_30 = find(d30 != 0, 1) - 1
d100 = big_factorial(100);
ndigits_100 = numel(d100)
digit_sum_100 = sum(d100)
trailing_zeros_100 = find(d100 != 0, 1) - 1
first_digits_100 = big_str(d100(end-9:end))
approx = factorial(100);
printf("%.6e\n", approx);
legendre = sum(floor(100 ./ 5 .^ (1:3)))
exact_until = 0;
for n = 1:30
  if strcmp(sprintf('%d', factorial(n)), big_str(big_factorial(n)))
    exact_until = n;
  else
    break;
  end
end
exact_until
p = 1;
pow2 = 1;
for k = 1:100
  pow2 = big_mul_small(pow2, 2);
end
two_to_100 = big_str(pow2)
digit_sum_pow = sum(pow2)
stirling = sqrt(2 * pi * 20) * (20 / exp(1))^20;
printf("stirling ratio %.4f\n", stirling / factorial(20));
printf("done\n");
