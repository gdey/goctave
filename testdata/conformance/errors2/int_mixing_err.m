% mixing integer classes in arithmetic and concatenation
try, int8(1) + int16(1), catch err, disp(err.message); disp(err.identifier); end
try, int8(1) * uint8(1), catch err, disp(err.message); end
try, int32(1) - int64(1), catch err, disp(err.message); end
try, uint8(1) ./ int8(1), catch err, disp(err.message); end
try, int8(1) == int16(1), catch err, disp(err.message); end
try, int8(1) < uint8(1), catch err, disp(err.message); end
try, int8(1) & int16(1), catch err, disp(err.message); end
try, [int8(1) int16(1)], catch err, disp(err.message); end
try, class([int8(1) int16(1)]), catch err, disp(err.message); end
try, class([int16(1) int8(1)]), catch err, disp(err.message); end
try, class([uint8(1); int32(1)]), catch err, disp(err.message); end
try, int8(1) + single(1), catch err, disp(err.message); end
try, int8(1) + true, catch err, disp(err.message); end
try, int8(1) + 'a', catch err, disp(err.message); end
try, int8(5) ^ int8(2), catch err, disp(err.message); end
try, int8(2) .^ int16(2), catch err, disp(err.message); end
try, int8(1) + (1 + 2i), catch err, disp(err.message); end
try, bitand(int8(1), int16(1)), catch err, disp(err.message); end
try, mod(int8(5), int16(3)), catch err, disp(err.message); end
try, max(int8(1), int16(2)), catch err, disp(err.message); end
try, int8([1 2]) * int8([1; 2]), catch err, disp(err.message); end
try, int8([1 2; 3 4]) * int8([1 2; 3 4]), catch err, disp(err.message); end
try, int8([1 2; 3 4]) * [1 2; 3 4], catch err, disp(err.message); end
try, int8([1 2; 3 4]) \ int8([1; 2]), catch err, disp(err.message); end
try, x = int8([1 2 3]); x(2) = int16(5); class(x), catch err, disp(err.message); end
try, x = int8([1 2 3]); x(2) = 2.7, catch err, disp(err.message); end
try, x = [1 2 3]; x(2) = int8(5), catch err, disp(err.message); end
printf("done\n");
