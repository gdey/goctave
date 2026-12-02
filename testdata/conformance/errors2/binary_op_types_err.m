% binary operators on cells, structs, handles and strings
try, {1} + 1, catch err, disp(err.message); disp(err.identifier); end
try, 1 + {1}, catch err, disp(err.message); end
try, {1} + {1}, catch err, disp(err.message); end
try, {1} / 2, catch err, disp(err.message); end
try, {1} * 2, catch err, disp(err.message); end
try, {1} .* {2}, catch err, disp(err.message); end
try, struct('a', 1) + 1, catch err, disp(err.message); disp(err.identifier); end
try, 1 - struct('a', 1), catch err, disp(err.message); end
try, struct('a', 1) == struct('a', 1), catch err, disp(err.message); end
try, @sin + 1, catch err, disp(err.message); end
try, @sin == @sin, catch err, disp(err.message); end
try, -{1}, catch err, disp(err.message); end
try, {1}', catch err, disp(err.message); end
try, -struct('a', 1), catch err, disp(err.message); end
try, !struct('a', 1), catch err, disp(err.message); end
try, {1} < 2, catch err, disp(err.message); end
try, {1} & true, catch err, disp(err.message); end
try, 'a' + {1}, catch err, disp(err.message); end
try, true + {1}, catch err, disp(err.message); end
try, int8(1) + {1}, catch err, disp(err.message); end
try, {1} ^ 2, catch err, disp(err.message); end
try, 2 .^ {1}, catch err, disp(err.message); end
try, (1:3) + {1}, catch err, disp(err.message); end
try, single(1) + struct(), catch err, disp(err.message); end
try, x = {1}; x += 1, catch err, disp(err.message); end
try, x = {1}; x++, catch err, disp(err.message); end
try, 'abc' * [1 2], catch err, disp(err.message); end
try, 'abc' * 2, catch err, disp(err.message); end
printf("done\n");
