% nonconformant comparisons and logical operators
try, [1 2] == [1 2 3], catch err, disp(err.message); disp(err.identifier); end
try, [1 2] != [1 2 3], catch err, disp(err.message); end
try, [1 2] < [1 2 3], catch err, disp(err.message); end
try, [1 2] <= [1 2 3], catch err, disp(err.message); end
try, [1 2] > [1 2 3], catch err, disp(err.message); end
try, [1 2] >= [1 2 3], catch err, disp(err.message); end
try, [1 2] & [1 2 3], catch err, disp(err.message); end
try, [1 2] | [1 2 3], catch err, disp(err.message); end
try, 'abc' == 'ab', catch err, disp(err.message); end
try, 'abc' == 'abcd', catch err, disp(err.message); end
try, xor([1 2], [1 2 3]), catch err, disp(err.message); end
try, [1 2] && [1 2 3], catch err, disp(err.message); end
try, [1 2] || [], catch err, disp(err.message); end
try, [] || true, catch err, disp(err.message); end
try, [] && true, catch err, disp(err.message); end
try, eq([1 2], [1 2 3]), catch err, disp(err.message); end
try, and([1 2], [1 2 3]), catch err, disp(err.message); end
try, {1} == {1}, catch err, disp(err.message); end
try, !{1}, catch err, disp(err.message); end
try, [1 NaN] & 1, catch err, disp(err.message); end
try, NaN | 1, catch err, disp(err.message); end
try, !NaN, catch err, disp(err.message); end
printf("done\n");
