% ismember with index output, rows, cellstr and mixed kinds
a = ismember(2, [1 2 3])
b = ismember([1 5 2], [1 2 3])
[tf, loc] = ismember([1 5 2 2], [2 1 2])
c = ismember([1 2; 3 4], [2 3])
[tf, loc] = ismember([1 2; 3 4], [2 3])
d = ismember('a', 'abc')
f = ismember('abc', 'cb')
g = ismember('apple', {'apple', 'pear'})
h = ismember({'apple', 'fig'}, {'apple', 'pear'})
[tf, loc] = ismember({'apple', 'fig', 'pear'}, {'pear', 'apple'})
k = ismember([], [1 2])
m = ismember(1, [])
n = ismember(NaN, [1 NaN])
try, p = ismember([1 2; 3 4], [3 4; 5 6], 'rows'), catch err, disp(err.message); end
try, [tf, loc] = ismember([3 4; 9 9], [1 2; 3 4], 'rows'), catch err, disp(err.message); end
try, q = ismember({'a'}, 'a'), catch err, disp(err.message); end
try, r = ismember('a', {'abc'}), catch err, disp(err.message); end
try, s = ismember(1, {1, 2}), catch err, disp(err.message); end
try, t = ismember({1}, {1, 2}), catch err, disp(err.message); end
try, u = ismember('', {'', 'a'}), catch err, disp(err.message); end
try, v = ismember({''}, {'a'}), catch err, disp(err.message); end
try, w = ismember(int8(2), [1 2 3]), catch err, disp(err.message); end
try, x = ismember(2, int8([1 2 3])), catch err, disp(err.message); end
try, y = ismember(true, [0 1]), catch err, disp(err.message); end
try, z = ismember('b', ['ab'; 'cd']), catch err, disp(err.message); end
printf("done\n");
