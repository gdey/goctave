% out of bound reads on named matrices
A = [1 2 3; 4 5 6];
try, A(3, 1), catch err, disp(err.message); disp(err.identifier); end
try, A(1, 4), catch err, disp(err.message); end
try, A(3, 4), catch err, disp(err.message); end
try, A(7), catch err, disp(err.message); end
try, A(3, :), catch err, disp(err.message); end
try, A(:, 4), catch err, disp(err.message); end
try, A([1 3], 1), catch err, disp(err.message); end
try, A(1, [1 5]), catch err, disp(err.message); end
try, A(1, 1, 2), catch err, disp(err.message); end
try, A(end + 1, 1), catch err, disp(err.message); end
try, A(1, end + 1), catch err, disp(err.message); end
try, A(2, 3, 1), catch err, disp(err.message); end
try, A(0, 1), catch err, disp(err.message); end
try, A(1, 0), catch err, disp(err.message); end
try, A(logical([1 1 1]), 1), catch err, disp(err.message); end
printf("done\n");
