% cast and class conversion functions
try, a = cast(5, 'int8'), catch err, disp(err.message); end
try, b = cast(300, 'uint8'), catch err, disp(err.message); end
try, c = cast(-5, 'uint8'), catch err, disp(err.message); end
try, d = cast(2.5, 'int32'), catch err, disp(err.message); end
try, f = cast(int8(5), 'double'), catch err, disp(err.message); end
try, g = cast(5, 'single'), catch err, disp(err.message); end
try, h = cast(1, 'logical'), catch err, disp(err.message); end
try, k = cast(65, 'char'), catch err, disp(err.message); end
try, m = cast('a', 'double'), catch err, disp(err.message); end
try, n = cast(5, 'cell'), catch err, disp(err.message); end
try, p = cast(5, 'bogus'), catch err, disp(err.message); end
try, q = cast(5, 'like', int8(1)), catch err, disp(err.message); end
try, r = cast([1.5 2.5], 'int8'), catch err, disp(err.message); end
try, s = cast({1}, 'double'), catch err, disp(err.message); end
try, t = class(cast(true, 'int8')), catch err, disp(err.message); end
try, u = double('a'), catch err, disp(err.message); end
try, v = double(true), catch err, disp(err.message); end
try, w = double(int8(-5)), catch err, disp(err.message); end
try, x = double(single(0.1)) == 0.1, catch err, disp(err.message); end
try, y = single(0.1) == 0.1, catch err, disp(err.message); end
try, z = double(single(0.5)) == 0.5, catch err, disp(err.message); end
try, single(1e40), catch err, disp(err.message); end
try, single(-1e40), catch err, disp(err.message); end
try, single(1e-50), catch err, disp(err.message); end
try, single(16777217), catch err, disp(err.message); end
try, double(single(16777217)), catch err, disp(err.message); end
try, class(single(1) * 2), catch err, disp(err.message); end
try, class(single(1) * int8(2)), catch err, disp(err.message); end
try, class(int8(1) * 2.5), catch err, disp(err.message); end
try, class(true * 2), catch err, disp(err.message); end
try, class('a' * 2), catch err, disp(err.message); end
try, class(true * true), catch err, disp(err.message); end
try, class('a' * 'a'), catch err, disp(err.message); end
try, class(true * 'a'), catch err, disp(err.message); end
try, class(single(1) * true), catch err, disp(err.message); end
try, class(single(1) * 'a'), catch err, disp(err.message); end
try, class(int8(1) * true), catch err, disp(err.message); end
try, class(int8(1) * 'a'), catch err, disp(err.message); end
try, class([single(1) 2]), catch err, disp(err.message); end
try, class([int8(1) single(2)]), catch err, disp(err.message); end
try, class(['a' true]), catch err, disp(err.message); end
try, class([true 1]), catch err, disp(err.message); end
try, class({1}(1)), catch err, disp(err.message); end
printf("done\n");
