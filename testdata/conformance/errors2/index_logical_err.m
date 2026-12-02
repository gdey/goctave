% logical masks that are too long or contain out-of-range true values
x = [10 20 30];
try, x(logical([1 0 1 1])), catch err, disp(err.message); disp(err.identifier); end
try, x(logical([1 0 1 0])), catch err, disp(err.message); end
try, x(logical([0 0 0 0 1])), catch err, disp(err.message); end
x(logical([1 0]))
x(logical([0 0 0]))
A = [1 2; 3 4];
try, A(logical([1 0 1]), 1), catch err, disp(err.message); end
try, A(logical([1 1 1 1 1])), catch err, disp(err.message); end
try, A(true(3, 3)), catch err, disp(err.message); end
A(logical([1 0; 0 1]))
A(logical([1 1]), logical([0 1]))
try, x(logical([1 0 1 1])) = 5, catch err, disp(err.message); end
c = {1, 2};
try, c(logical([0 0 1])), catch err, disp(err.message); end
try, c{logical([0 0 1])}, catch err, disp(err.message); end
printf("done\n");
