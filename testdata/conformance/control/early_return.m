1;
% return leaves a function immediately
function r = first_negative(v)
  r = 0;
  for k = 1:numel(v)
    if v(k) < 0
      r = k;
      return;
    end
  end
  r = -1;
end
function show(x)
  if x < 0
    disp("negative, returning");
    return;
  end
  printf("value %d\n", x);
end
printf("%d\n", first_negative([3 4 -1 5 -2]));
printf("%d\n", first_negative([3 4 5]));
printf("%d\n", first_negative([]));
show(5);
show(-5);
function r = nested_exit(n)
  r = 0;
  while true
    for k = 1:n
      r += k;
      if r > 10
        return;
      end
    end
  end
end
printf("%d\n", nested_exit(3));
