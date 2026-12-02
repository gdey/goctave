1;
% persistent variables keep their value between calls
function r = next_id()
  persistent n
  if isempty(n)
    n = 0;
  end
  n++;
  r = n;
end
function r = running_total(x)
  persistent total = 0;
  total += x;
  r = total;
end
function r = other_counter()
  persistent n
  if isempty(n)
    n = 100;
  end
  n += 10;
  r = n;
end
printf("%d %d %d\n", next_id(), next_id(), next_id());
printf("%d\n", running_total(5));
printf("%d\n", running_total(7));
printf("%d\n", other_counter());
printf("%d\n", next_id());
printf("%d\n", other_counter());
for k = 1:3
  t = running_total(1);
end
printf("%d\n", t);
