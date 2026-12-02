% building results inside loops
squares = [];
for k = 1:5
  squares(end + 1) = k^2;
end
disp(squares);
evens = [];
k = 0;
while numel(evens) < 4
  k++;
  if mod(k, 2) == 0
    evens = [evens k];
  end
end
disp(evens);
fib = [1 1];
for k = 3:10
  fib(k) = fib(k - 1) + fib(k - 2);
end
disp(fib);
s = "";
for ch = "hello"
  s = [ch s];
end
disp(s);
T = zeros(3);
for r = 1:3
  for c = 1:3
    T(r, c) = r * c;
  end
end
disp(T);
words = {};
for k = 1:3
  words{end + 1} = sprintf("w%d", k);
end
printf("%s ", words{:});
printf("\n");
