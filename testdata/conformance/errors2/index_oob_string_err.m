% out of bound reads on strings and char matrices
s = 'hello';
try, s(6), catch err, disp(err.message); disp(err.identifier); end
try, s(0), catch err, disp(err.message); end
try, s(2, 1), catch err, disp(err.message); end
try, s(1, 9), catch err, disp(err.message); end
try, s([1 8]), catch err, disp(err.message); end
try, s(1.5), catch err, disp(err.message); end
try, s{1}, catch err, disp(err.message); end
try, s.x, catch err, disp(err.message); end
m = ['ab'; 'cd'];
try, m(3, 1), catch err, disp(err.message); end
try, m(5), catch err, disp(err.message); end
e = '';
try, e(1), catch err, disp(err.message); end
try, s(-1), catch err, disp(err.message); end
try, s('a'), catch err, disp(err.message); end
printf("done\n");
