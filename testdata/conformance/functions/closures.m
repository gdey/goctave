1;
% closures capture values at creation time
function f = make_adder(n)
  f = @(x) x + n;
end
function f = make_power(p)
  f = @(x) x .^ p;
end
function fs = make_scalers(factors)
  fs = cell(1, numel(factors));
  for k = 1:numel(factors)
    fk = factors(k);
    fs{k} = @(x) x * fk;
  end
end
add5 = make_adder(5);
add10 = make_adder(10);
printf("%d %d\n", add5(1), add10(1));
cube = make_power(3);
disp(cube([1 2 3]));
fs = make_scalers([2 3 4]);
for k = 1:3
  printf("%d ", fs{k}(10));
end
printf("\n");
base = 1;
adders = {};
for k = 1:3
  adders{k} = @(x) x + base * k;
end
base = 1000;
printf("%d %d %d\n", adders{1}(0), adders{2}(0), adders{3}(0));
counter = 0;
bump = @() counter + 1;
counter = bump();
counter = bump();
printf("%d\n", counter);
