1;
% functions returning different kinds of values
function m = make_matrix(n)
  m = reshape(1:n * n, n, n)';
end
function s = make_string(n)
  s = repmat("ab", 1, n);
end
function c = make_cell()
  c = {1, "two", [3 3 3]};
end
function st = make_struct(name, age)
  st.name = name;
  st.age = age;
end
function h = make_handle()
  h = @(x) x * 2;
end
function r = make_empty()
  r = [];
end
disp(make_matrix(2));
disp(make_string(3));
c = make_cell();
printf("%d %s %d\n", c{1}, c{2}, numel(c{3}));
p = make_struct("Ann", 30);
printf("%s %d\n", p.name, p.age);
printf("%d\n", make_handle()(21));
printf("%d\n", isempty(make_empty()));
printf("%d\n", make_matrix(3)(2, 3));
printf("%s\n", make_struct("Bob", 5).name);
printf("%d\n", numel(make_cell(){3}));
