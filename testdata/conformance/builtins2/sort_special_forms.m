% sort on cellstr and complex values
c = {'pear', 'apple', 'fig', 'Apple', 'apple2', ''};
a = sort(c)
[s, i] = sort(c)
try, b = sort(c, 'descend'), catch err, disp(err.message); end
try, d = sort({'b'; 'a'; 'c'}), catch err, disp(err.message); end
try, [s, i] = sort({'b', 'a', 'b', 'a'}), catch err, disp(err.message); end
z = [3+4i, 1, -2, 2i, 1-1i];
f = sort(z)
[s, i] = sort(z)
g = sort(z, 'descend')
try, h = sort([1+1i, 1-1i, -1+1i, -1-1i]), catch err, disp(err.message); end
try, k = sort({1, 2}), catch err, disp(err.message); end
try, m = sort({'a', 1}), catch err, disp(err.message); end
try, n = sort(['b'; 'a'; 'c']), catch err, disp(err.message); end
try, p = sort(['ba'; 'ab']), catch err, disp(err.message); end
try, q = sort(['ba'; 'ab'], 2), catch err, disp(err.message); end
try, r = sort({'abc', 'ab', 'abcd', 'a'}), catch err, disp(err.message); end
try, t = sort({'B', 'a', 'A', 'b'}), catch err, disp(err.message); end
try, u = sort({'10', '9', '100'}), catch err, disp(err.message); end
try, issorted([1 2 2 3]), catch err, disp(err.message); end
try, issorted([3 1]), catch err, disp(err.message); end
try, issorted({'a', 'b'}), catch err, disp(err.message); end
try, v = sortrows([3 1; 1 2; 2 0; 1 1]), catch err, disp(err.message); end
try, [v, vi] = sortrows([3 1; 1 2; 2 0; 1 1], -1), catch err, disp(err.message); end
try, w = sortrows([3 1; 1 2; 2 0; 1 1], [1 -2]), catch err, disp(err.message); end
try, x = sortrows({'b', 'x'; 'a', 'y'}), catch err, disp(err.message); end
try, y = sortrows(['cb'; 'ab'; 'ca']), catch err, disp(err.message); end
printf("done\n");
