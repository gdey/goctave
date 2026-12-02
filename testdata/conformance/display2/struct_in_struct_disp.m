% struct arrays and cells nested inside struct fields
s.people = struct('name', {'ann', 'bob'}, 'age', {30, 40});
s.tags = {'x', 'y'};
s
s.people
s.people(2)
p.q(3).r = 5
p.q
p.q(3)
printf("done\n");
