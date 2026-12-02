% iterating over the fields of a struct
s = struct('x', 1, 'y', 'two', 'z', [3 4]);
for [val, key] = s
  printf("%s:%s ", key, class(val));
end
printf("\n");
total = 0;
t = struct('a', 10, 'b', 20, 'c', 30);
for [v, k] = t
  total += v;
end
printf("%d\n", total);
keys = '';
for [v, k] = t
  keys = [keys k];
end
disp(keys);
