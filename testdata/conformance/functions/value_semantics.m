1;
% arguments are passed by value
function v = set_first(v)
  v(1) = 99;
end
function modify(v)
  v(1) = -1;
end
function s = add_field(s)
  s.added = true;
end
function c = append(c, item)
  c{end + 1} = item;
end
a = [1 2 3];
b = set_first(a);
disp(a);
disp(b);
modify(a);
disp(a);
s = struct("x", 1);
t = add_field(s);
printf("%d %d\n", isfield(s, "added"), isfield(t, "added"));
c = {1};
d = append(c, 2);
printf("%d %d\n", numel(c), numel(d));
m = [1 2; 3 4];
n = m;
n(1, 1) = 100;
printf("%d %d\n", m(1, 1), n(1, 1));
a = set_first(a);
disp(a);
