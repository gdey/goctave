% brace indexing on values that are not cells
x = [1 2 3];
try, x{1}, catch err, disp(err.message); disp(err.identifier); end
try, x{1} = 5, catch err, disp(err.message); disp(err.identifier); end
s = 'abc';
try, s{1}, catch err, disp(err.message); end
try, s{1} = 'z', catch err, disp(err.message); end
t.a = 1;
try, t{1}, catch err, disp(err.message); end
try, t{1} = 1, catch err, disp(err.message); end
f = @sin;
try, f{1}, catch err, disp(err.message); end
b = true;
try, b{1}, catch err, disp(err.message); end
try, eval('5{1}'), catch err, disp(err.message); end
c = {1, {2}};
try, c{1}{1}, catch err, disp(err.message); end
try, c{2}{1}{1}, catch err, disp(err.message); end
e = [];
try, e{2} = 1, catch err, disp(err.message); end
try, c(1){1}, catch err, disp(err.message); end
try, c{1} + c, catch err, disp(err.message); end
printf("done\n");
