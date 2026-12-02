1;
% structs are passed and assigned by value
function p = birthday(p)
  p.age += 1;
end
function reset(p)
  p.age = 0;
end
function r = make(name)
  r = struct('name', name, 'age', 0, 'tags', {{}});
end
function p = add_tag(p, t)
  p.tags{end + 1} = t;
end
a = make('Ann');
b = birthday(a);
printf("%d %d\n", a.age, b.age);
reset(b);
printf("%d\n", b.age);
c = b;
c.name = 'Copy';
printf("%s %s\n", b.name, c.name);
a = add_tag(a, 'x');
a = add_tag(a, 'y');
printf("%d %s\n", numel(a.tags), a.tags{2});
printf("%d\n", numel(b.tags));
arr = [a, b];
arr(1).age = 50;
printf("%d %d\n", a.age, arr(1).age);
