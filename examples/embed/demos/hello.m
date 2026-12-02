% Built-in demo: printed output, a loop and a user function
function r = collatz_steps(n)
  r = 0;
  while n != 1
    if mod(n, 2) == 0
      n = n / 2;
    else
      n = 3 * n + 1;
    end
    r++;
  end
end

printf("Collatz steps\n");
for start = [6 7 27 97]
  printf("  %3d -> %3d steps\n", start, collatz_steps(start));
end

A = [2 1; 1 3]
b = [3; 5];
x = A \ b
