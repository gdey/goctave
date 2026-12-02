% nonconformant / \ ^ and .^
try, [1 2 3] / [1 2], catch err, disp(err.message); disp(err.identifier); end
try, [1 2; 3 4] / [1 2 3], catch err, disp(err.message); end
try, [1 2; 3 4] \ [1 2 3], catch err, disp(err.message); end
try, [1 2 3] \ [1 2], catch err, disp(err.message); end
try, [1 2 3] ^ 2, catch err, disp(err.message); disp(err.identifier); end
try, 2 ^ [1 2 3], catch err, disp(err.message); end
try, [1 2; 3 4] ^ [1 2; 3 4], catch err, disp(err.message); end
try, ones(2, 3) ^ 2, catch err, disp(err.message); end
try, [1 2 3] .^ [1 2], catch err, disp(err.message); end
try, [1 2; 3 4] ^ 0.5; disp('frac power ok'), catch err, disp(err.message); end
try, ones(2, 2, 2) ^ 2, catch err, disp(err.message); end
try, mpower([1 2 3], 2), catch err, disp(err.message); end
try, power([1 2 3], [1 2]), catch err, disp(err.message); end
try, rdivide([1 2 3], [1 2]), catch err, disp(err.message); end
try, x = [1 2 3]; x /= [1 2], catch err, disp(err.message); end
try, x = [1 2 3]; eval('x ^= 2'), catch err, disp(err.message); end
try, 2 ^ [1 2; 3 4] > 0, catch err, disp(err.message); end
[1 2 3] / 2
printf("done\n");
