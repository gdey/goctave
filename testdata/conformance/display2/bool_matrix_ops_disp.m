% display of logical results from matrix functions
a = any([1 0; 0 0])
b = all([1 1; 0 1])
c = isnan([1 NaN; Inf 2])
d = isinf([1 NaN; Inf 2])
f = isempty(zeros(0, 3))
g = ismember(2, [1 2 3])
h = ismember([1 5], [1 2 3])
k = islogical(true)
m = strcmp('a', {'a', 'b'})
n = [1 2 3] > [0 5 1]
p = !eye(2)
q = true(2) & false(2)
r = isspace('a b')
printf("done\n");
