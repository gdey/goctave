% nonconformant + and - (and working broadcasts)
try, [1 2] + [1 2 3], catch err, disp(err.message); disp(err.identifier); end
try, [1 2 3] - [1 2], catch err, disp(err.message); end
try, [1 2; 3 4] + [1 2 3], catch err, disp(err.message); end
try, ones(2, 3) - ones(3, 2), catch err, disp(err.message); end
try, ones(2, 2, 2) + ones(2, 2, 3), catch err, disp(err.message); end
try, [1; 2] + [1; 2; 3], catch err, disp(err.message); end
try, zeros(0, 3) + [1 2], catch err, disp(err.message); end
try, [] + [1 2], catch err, disp(err.message); end
try, 'abc' + 'ab', catch err, disp(err.message); end
try, int8([1 2]) + int8([1 2 3]), catch err, disp(err.message); end
try, true(1, 2) + true(1, 3), catch err, disp(err.message); end
try, x = [1 2 3]; x += [1 2], catch err, disp(err.message); end
try, x = [1 2 3]; x -= [1 2]', catch err, disp(err.message); end
try, plus([1 2], [1 2 3]), catch err, disp(err.message); end
try, minus([1 2], [1 2 3]), catch err, disp(err.message); end
[1 2] + [1; 2]
[] + 1
zeros(0, 3) + 1
zeros(0, 3) + zeros(1, 3)
printf("done\n");
