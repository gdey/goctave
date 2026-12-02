% out of bound reads on named vectors
x = [1 2 3];
try, x(5), catch err, disp(err.message); disp(err.identifier); end
try, x(4), catch err, disp(err.message); end
try, x(1, 4), catch err, disp(err.message); end
try, x(2, 1), catch err, disp(err.message); end
try, x([1 7]), catch err, disp(err.message); end
try, x(10:12), catch err, disp(err.message); end
try, x(end + 1), catch err, disp(err.message); end
c = [1; 2; 3];
try, c(4), catch err, disp(err.message); end
try, c(1, 2), catch err, disp(err.message); end
try, c(4, 1), catch err, disp(err.message); end
e = [];
try, e(1), catch err, disp(err.message); end
try, e(1, 1), catch err, disp(err.message); end
s = 5;
try, s(2), catch err, disp(err.message); end
try, s(1, 2), catch err, disp(err.message); end
try, s(2, 2), catch err, disp(err.message); end
r = 1:5;
try, r(6), catch err, disp(err.message); end
printf("done\n");
