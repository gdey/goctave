% bit operations with invalid types and values
try, bitshift(1.5, 1), catch err, disp(err.message); disp(err.identifier); end
try, bitshift('a', 1), catch err, disp(err.message); end
try, bitshift({1}, 1), catch err, disp(err.message); end
try, bitshift(1, 1.5), catch err, disp(err.message); end
try, bitshift(int8(1), int8(1)), catch err, disp(err.message); end
try, bitshift(1), catch err, disp(err.message); end
try, bitand(1.5, 1), catch err, disp(err.message); end
try, bitand(-1, 1), catch err, disp(err.message); end
try, bitand(1, {1}), catch err, disp(err.message); end
try, bitor(int8(1), 1.5), catch err, disp(err.message); end
try, bitor(int8(1), 300), catch err, disp(err.message); end
try, bitxor(true, true), catch err, disp(err.message); end
try, bitxor('a', 'b'), catch err, disp(err.message); end
try, bitand([1 2], [1 2 3]), catch err, disp(err.message); end
try, bitand(single(5), 3), catch err, disp(err.message); end
try, bitshift(int8(1), 10), catch err, disp(err.message); end
try, bitshift(int8(-1), 1), catch err, disp(err.message); end
try, bitshift(uint8(255), 1), catch err, disp(err.message); end
try, bitshift(uint8(255), -1), catch err, disp(err.message); end
try, bitshift(1, 60), catch err, disp(err.message); end
try, bitshift(16, -2, 3), catch err, disp(err.message); end
try, bitand(2^53, 1), catch err, disp(err.message); end
try, bitand(2^54, 1), catch err, disp(err.message); end
printf("done\n");
