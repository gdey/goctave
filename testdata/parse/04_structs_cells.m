% Struct and cell array manipulation.
people = struct('name', {'Ada', 'Grace', 'Edsger'}, 'born', {1815, 1906, 1930});
people(end+1).name = 'Barbara';
people(end).born = 1939;

for i = 1:numel(people)
  p = people(i);
  printf('%-8s %d\n', p.name, p.born);
end

db = struct();
db.count = 0;
db.items = {};
fields = {'alpha', 'beta', 'gamma'};
for k = 1:numel(fields)
  key = fields{k};
  db.(key) = k^2;
  db.items{end+1} = key;
  db.count++;
end

nested.a.b.c = [1 2 3];
nested.a.b.c(2) = 20;
nested.list{3}.value = 'deep';
v = nested.a.b.c(end);

c = cell(2, 3);
c{1, 2} = 'text';
c(2, :) = {1, [2 3], {4}};
[first, second] = c{2, 1:2};
flat = [c{2, 1}, c{2, 2}];
names = {people.name};
ages = 2024 - [people.born];
older = names(ages > 100);
s = cell2struct({1; 'two'}, {'one', 'two'}, 1);
if isfield(s, 'one') && ~isempty(s.two), disp(fieldnames(s)), end
t = rmfield(db, 'count');
for [val, key] = t
  disp(key);
end
m = containers_like({'k1', 'k2'}, {1, 2});

function out = containers_like(keys, vals)
  out = struct();
  for i = 1:numel(keys)
    out.(keys{i}) = vals{i};
  end
end
