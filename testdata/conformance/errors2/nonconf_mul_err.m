% nonconformant .* ./ and matrix *
try, [1 2] .* [1 2 3], catch err, disp(err.message); disp(err.identifier); end
try, [1 2] ./ [1 2 3], catch err, disp(err.message); end
try, [1 2] .\ [1 2 3], catch err, disp(err.message); end
try, [1 2 3] * [4 5 6], catch err, disp(err.message); disp(err.identifier); end
try, [1 2; 3 4] * [1 2 3], catch err, disp(err.message); end
try, ones(2, 3) * ones(2, 3), catch err, disp(err.message); end
try, [1; 2] * [3; 4], catch err, disp(err.message); end
try, ones(2, 2, 2) * ones(2, 2), catch err, disp(err.message); end
try, ones(2, 2, 2) * 2; disp('scalar ok'), catch err, disp(err.message); end
try, 'abc' * [1 2], catch err, disp(err.message); end
try, times([1 2], [1 2 3]), catch err, disp(err.message); end
try, mtimes([1 2], [1 2 3]), catch err, disp(err.message); end
try, zeros(0, 3) * zeros(2, 2), catch err, disp(err.message); end
try, x = [1 2 3]; x *= [1 2], catch err, disp(err.message); end
try, int8([1 2]) * int8([1 2]), catch err, disp(err.message); end
zeros(0, 3) * zeros(3, 2)
zeros(2, 0) * zeros(0, 3)
[1 2 3] * [4; 5; 6]
printf("done\n");
