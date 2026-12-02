% Horner evaluation, polynomial arithmetic by hand, continued fractions
1;
function v = horner(p, x)
  v = zeros(size(x));
  for c = p
    v = v .* x + c;
  end
end
function r = poly_add(p, q)
  n = max(numel(p), numel(q));
  r = [zeros(1, n - numel(p)), p] + [zeros(1, n - numel(q)), q];
end
function r = poly_mul(p, q)
  r = zeros(1, numel(p) + numel(q) - 1);
  for i = 1:numel(p)
    for j = 1:numel(q)
      r(i + j - 1) += p(i) * q(j);
    end
  end
end
function s = poly_str(p)
  s = '';
  n = numel(p) - 1;
  for k = 1:numel(p)
    c = p(k); e = n - k + 1;
    if c == 0, continue; end
    if isempty(s)
      if c < 0, sgn = '-'; else, sgn = ''; end
    elseif c < 0
      sgn = ' - ';
    else
      sgn = ' + ';
    end
    a = abs(c);
    if e == 0
      term = sprintf('%d', a);
    elseif a == 1
      term = 'x';
    else
      term = sprintf('%dx', a);
    end
    if e > 1, term = sprintf('%s^%d', term, e); end
    s = [s sgn term];
  end
  if isempty(s), s = '0'; end
end
function cf = cont_frac(num, den, maxterms)
  cf = [];
  while den != 0 && numel(cf) < maxterms
    a = floor(num / den);
    cf(end+1) = a;
    t = num - a * den;
    num = den;
    den = t;
  end
end
p = [2 -3 0 5];
q = [1 4];
v = horner(p, [0 1 2 -1])
same = isequal(v, polyval(p, [0 1 2 -1]))
s = poly_add(p, q)
m = poly_mul(p, q)
isequal(m, conv(p, q))
poly_str(p)
poly_str(q)
poly_str(m)
poly_str([1 0 -1])
poly_str([-1 1])
poly_str([0 0])
d = polyder(p)
poly_str(d)
sq = poly_mul([1 1], [1 1]);
cube = poly_mul(sq, [1 1])
binom4 = poly_mul(cube, [1 1])
cf = cont_frac(415, 93, 10)
cf2 = cont_frac(355, 113, 10)
num = 1; den = 0;
for a = fliplr(cf)
  t = num; num = a * num + den; den = t;
end
rebuilt = [num den]
h = [0 1]; k = [1 0];
for a = [1 2 2 2 2 2 2]
  h(end+1) = a * h(end) + h(end-1);
  k(end+1) = a * k(end) + k(end-1);
end
convergents = [h(3:end); k(3:end)]
printf("%.8f\n", h(end) / k(end));
printf("done\n");
