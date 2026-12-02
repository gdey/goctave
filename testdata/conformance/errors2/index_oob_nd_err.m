% out of bound reads on N-d arrays
B = reshape(1:24, 2, 3, 4);
try, B(3, 1, 1), catch err, disp(err.message); end
try, B(1, 4, 1), catch err, disp(err.message); end
try, B(1, 1, 5), catch err, disp(err.message); end
try, B(25), catch err, disp(err.message); end
try, B(1, 13), catch err, disp(err.message); end
try, B(3, 12), catch err, disp(err.message); end
try, B(1, 1, 1, 2), catch err, disp(err.message); end
try, B(2, 3, 4, 1), catch err, disp(err.message); end
try, B(:, :, 5), catch err, disp(err.message); end
try, B(0, 1, 1), catch err, disp(err.message); end
try, B(1, 1, 0), catch err, disp(err.message); end
B(2, 12)
B(2, 3, 4, 1, 1)
printf("done\n");
