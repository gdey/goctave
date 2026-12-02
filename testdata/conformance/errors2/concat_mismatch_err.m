% concatenation dimension mismatches
try, [1 2; 3], catch err, disp(err.message); disp(err.identifier); end
try, [[1 2]; [3 4 5]], catch err, disp(err.message); end
try, [[1; 2], [3; 4; 5]], catch err, disp(err.message); end
try, [1 2 3; 4 5], catch err, disp(err.message); end
try, ['abc'; 'de'], catch err, disp(err.message); end
try, ["abc"; "de"], catch err, disp(err.message); end
try, [{1, 2}; {3}], catch err, disp(err.message); end
try, [ones(2, 2), ones(3, 3)], catch err, disp(err.message); end
try, [ones(2, 2); ones(3, 3)], catch err, disp(err.message); end
try, horzcat([1; 2], [1; 2; 3]), catch err, disp(err.message); end
try, vertcat([1 2], [1 2 3]), catch err, disp(err.message); end
try, cat(3, [1 2], [1 2 3]), catch err, disp(err.message); end
try, cat(1, [1 2], [1 2 3]), catch err, disp(err.message); end
try, [struct('a', 1), struct('b', 2)], catch err, disp(err.message); end
try, [struct('a', 1), 5], catch err, disp(err.message); end
try, [{1}, struct('a', 1)], catch err, disp(err.message); end
try, [@sin, @cos], catch err, disp(err.message); end
try, x = [1, {2}], catch err, disp(err.message); end
try, x = ['a', {2}], catch err, disp(err.message); end
try, [zeros(1, 0); 5], catch err, disp(err.message); end
try, [[], 1 2 3], catch err, disp(err.message); end
try, [zeros(0, 3); 1 2 3], catch err, disp(err.message); end
try, [zeros(0, 2); 1 2 3], catch err, disp(err.message); end
printf("done\n");
