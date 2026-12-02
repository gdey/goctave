1;  % script file: definitions follow

function r = fact(n)
  if n <= 1
    r = 1;
  else
    r = n * fact(n - 1);
  end
end

function r = fib(n)
  persistent memo
  if isempty(memo), memo = containers_init(); end
  if n <= 2
    r = 1;
    return
  end
  if numel(memo) >= n && memo(n) > 0
    r = memo(n);
    return
  end
  r = fib(n - 1) + fib(n - 2);
  memo(n) = r;
end

function m = containers_init()
  m = zeros(1, 64);
end

function hanoi(n, from, to, via)
  if n == 0, return; end
  hanoi(n - 1, from, via, to);
  printf('move disk %d from %s to %s\n', n, from, to);
  hanoi(n - 1, via, to, from);
end

function g = gcd_rec(a, b)
  if b == 0
    g = a;
  else
    g = gcd_rec(b, mod(a, b));
  end
end

disp(fact(5));
disp(fib(20));
hanoi(3, 'A', 'C', 'B');
printf('%d\n', gcd_rec(48, 18));
