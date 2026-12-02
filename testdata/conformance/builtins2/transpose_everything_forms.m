% transpose and ctranspose applied to every kind of value
try, a = [1 2 3]', catch err, disp(err.message); end
try, b = [1 2; 3 4]', catch err, disp(err.message); end
try, c = [1+2i 3-4i]', catch err, disp(err.message); end
try, d = [1+2i 3-4i].', catch err, disp(err.message); end
try, f = ('abc')', catch err, disp(err.message); end
try, g = {1, 'a'; 2, 'b'}', catch err, disp(err.message); end
try, h = true(1, 2)', catch err, disp(err.message); end
try, k = int8([1 2; 3 4])', catch err, disp(err.message); end
try, m = single([1.5 2.5])', catch err, disp(err.message); end
try, n = 5', catch err, disp(err.message); end
try, p = (1:3)', catch err, disp(err.message); end
try, q = []', catch err, disp(err.message); end
try, r = zeros(0, 3)', catch err, disp(err.message); end
try, size(zeros(0, 3)'), catch err, disp(err.message); end
try, s = struct('a', {1, 2})'; catch err, disp(err.message); end
try, size(s), catch err, disp(err.message); end
try, t = ones(2, 2, 2)', catch err, disp(err.message); end
try, eval('u = @sin'''), catch err, disp(err.message); end
try, v = transpose([1 2 3]), catch err, disp(err.message); end
try, w = ctranspose([1i 2]), catch err, disp(err.message); end
try, x = [1 2 3]'', catch err, disp(err.message); end
try, y = {}', catch err, disp(err.message); end
try, z = '''', catch err, disp(err.message); end
try, (1i)', catch err, disp(err.message); end
try, 1i', catch err, disp(err.message); end
try, [1i 2]'.', catch err, disp(err.message); end
try, -[1 2]', catch err, disp(err.message); end
try, [1 2]' * [3 4], catch err, disp(err.message); end
try, [1 2] * [3 4]', catch err, disp(err.message); end
try, 2^[1 2]'(1), catch err, disp(err.message); end
try, eye(2)', catch err, disp(err.message); end
try, (1:0)', catch err, disp(err.message); end
try, size((1:0)'), catch err, disp(err.message); end
printf("done\n");
