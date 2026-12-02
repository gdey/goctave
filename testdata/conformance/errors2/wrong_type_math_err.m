% wrong-type arguments to numeric built-ins
sin('a')
try, sin({1}), catch err, disp(err.message); disp(err.identifier); end
try, sum({1}), catch err, disp(err.message); end
try, sin(struct('a', 1)), catch err, disp(err.message); end
try, abs({1}), catch err, disp(err.message); end
try, sqrt('a'), catch err, disp(err.message); end
try, exp({1, 2}), catch err, disp(err.message); end
try, max({1, 2}), catch err, disp(err.message); end
try, floor({1}), catch err, disp(err.message); end
try, cumsum({1}), catch err, disp(err.message); end
try, prod(struct()), catch err, disp(err.message); end
try, mod({1}, 2), catch err, disp(err.message); end
try, sin(@sin), catch err, disp(err.message); end
try, zeros({1}), catch err, disp(err.message); end
try, zeros(1.5), catch err, disp(err.message); end
try, zeros(-1), catch err, disp(err.message); end
try, ones(2, 'nosuchclass'), catch err, disp(err.message); end
try, numel({1}, 1, 2), catch err, disp(err.message); end
try, numel([1 2 3], 1), catch err, disp(err.message); end
try, numel([1 2 3], ':'), catch err, disp(err.message); end
try, numel([1 2 3], [1 2], 1), catch err, disp(err.message); end
try, sum(1, 2, 3, 4), catch err, disp(err.message); end
try, sum([1 2], 'x'), catch err, disp(err.message); end
try, sum([1 2], 0), catch err, disp(err.message); end
try, sum([1 2], 1.5), catch err, disp(err.message); end
try, reshape(1:6, 4, 2), catch err, disp(err.message); end
try, reshape(1:6, [], 4), catch err, disp(err.message); end
try, repmat(), catch err, disp(err.message); end
try, linspace(), catch err, disp(err.message); end
printf("done\n");
