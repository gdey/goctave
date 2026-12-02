% out of bound reads on unnamed temporaries and expressions
try, [1 2 3](5), catch err, disp(err.message); end
try, ones(2, 3)(3, 1), catch err, disp(err.message); end
try, ones(2, 3)(1, 4), catch err, disp(err.message); end
try, ones(2, 3)(7), catch err, disp(err.message); end
try, (1:3)(4), catch err, disp(err.message); end
try, 'abc'(4), catch err, disp(err.message); end
try, {1, 2}{3}, catch err, disp(err.message); end
try, {1, 2}(3), catch err, disp(err.message); end
try, magic(3)(4, 4), catch err, disp(err.message); end
try, [1 2 3](0), catch err, disp(err.message); end
try, [1 2 3](1.5), catch err, disp(err.message); end
try, zeros(2, 2)(1, 1, 2), catch err, disp(err.message); end
x = [1 2 3];
try, (x + 1)(5), catch err, disp(err.message); end
try, x'(4), catch err, disp(err.message); end
try, y = sin(x)(4); catch err, disp(err.message); end
try, eval('5(2)'), catch err, disp(err.message); end
try, pi(3), catch err, disp(err.message); end
printf("done\n");
