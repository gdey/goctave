% FizzBuzz three ways
for k = 1:15
  if mod(k, 15) == 0
    printf("FizzBuzz\n");
  elseif mod(k, 3) == 0
    printf("Fizz\n");
  elseif mod(k, 5) == 0
    printf("Buzz\n");
  else
    printf("%d\n", k);
  end
end
out = cell(1, 15);
for k = 1:15
  s = "";
  if !mod(k, 3), s = [s "Fizz"]; end
  if !mod(k, 5), s = [s "Buzz"]; end
  if isempty(s), s = num2str(k); end
  out{k} = s;
end
disp(strjoin(out, " "));
n = 1:30;
printf("%d %d %d\n", sum(!mod(n, 3) & mod(n, 5)), sum(mod(n, 3) & !mod(n, 5)), sum(!mod(n, 15)));
