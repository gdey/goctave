% num2cell and cell2mat
a = num2cell([1 2 3])
b = num2cell([1 2; 3 4])
c = num2cell('abc')
d = num2cell([])
f = num2cell(5)
g = cell2mat({1, 2, 3})
h = cell2mat({1, 2; 3, 4})
k = cell2mat({[1 2], [3]; [4 5], [6]})
m = cell2mat({'ab', 'cd'})
n = cell2mat({})
p = cell2mat({[1; 2], [3; 4]})
try, q = num2cell([1 2; 3 4], 1), catch err, disp(err.message); end
try, r = num2cell([1 2; 3 4], 2), catch err, disp(err.message); end
try, s = num2cell({1, 2}), catch err, disp(err.message); end
try, t = num2cell(struct('a', {1, 2})), catch err, disp(err.message); end
try, u = num2cell(true(1, 2)), catch err, disp(err.message); end
try, v = num2cell(int8([1 2])), catch err, disp(err.message); end
try, w = cell2mat({1, 'a'}), catch err, disp(err.message); end
try, x = cell2mat({[1 2], [3; 4]}), catch err, disp(err.message); end
try, y = cell2mat({{1}, {2}}), catch err, disp(err.message); end
try, z = cell2mat({true, false}), catch err, disp(err.message); end
try, class(cell2mat({true, false})), catch err, disp(err.message); end
try, cell2mat({int8(1), int8(2)}), catch err, disp(err.message); end
try, cell2mat({int8(1), 2}), catch err, disp(err.message); end
try, cell2mat({[]}), catch err, disp(err.message); end
try, cell2mat({[], 1}), catch err, disp(err.message); end
try, cell2mat({'a'; 'bc'}), catch err, disp(err.message); end
try, cell2mat({struct('a', 1), struct('a', 2)}), catch err, disp(err.message); end
try, size(cell2mat(cell(0, 3))), catch err, disp(err.message); end
try, cell2mat(5), catch err, disp(err.message); end
try, cell2mat({1 2}'), catch err, disp(err.message); end
try, size(num2cell(zeros(0, 3))), catch err, disp(err.message); end
try, mat2cell([1 2 3 4], 1, [2 2]), catch err, disp(err.message); end
try, mat2cell([1 2; 3 4; 5 6], [1 2], [1 1]), catch err, disp(err.message); end
try, mat2cell('abcd', 1, [1 3]), catch err, disp(err.message); end
printf("done\n");
