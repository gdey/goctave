% out of bound reads on cells with () and {}
c = {1, 'two', [3 4]};
try, c{4}, catch err, disp(err.message); disp(err.identifier); end
try, c(4), catch err, disp(err.message); end
try, c{1, 4}, catch err, disp(err.message); end
try, c{2, 1}, catch err, disp(err.message); end
try, c{0}, catch err, disp(err.message); end
try, c(0), catch err, disp(err.message); end
try, c{1.5}, catch err, disp(err.message); end
try, c{3}(5), catch err, disp(err.message); end
try, c{2}(4), catch err, disp(err.message); end
try, c{1}{1}, catch err, disp(err.message); end
try, x = c{[]}; catch err, disp(err.message); end
d = {};
try, d{1}, catch err, disp(err.message); end
try, d(1), catch err, disp(err.message); end
try, x = d{:}; catch err, disp(err.message); end
m = {1, 2; 3, 4};
try, m{3, 1}, catch err, disp(err.message); end
try, m{5}, catch err, disp(err.message); end
printf("done\n");
