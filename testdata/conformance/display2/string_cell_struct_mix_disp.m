% deeply mixed containers
a = {struct('c', {{1, 'x'}})}
b = struct('c', {{struct('d', 1)}})
c = {1, {2, struct('e', {{3}})}}
d.list = {struct('k', 1), struct('k', 2)};
d
f = {'abc'; ['de'; 'fg']}
g = {{}, [], '', struct()}
printf("done\n");
