% func2str, str2func, feval forms
try, a = func2str(@sin), catch err, disp(err.message); end
try, b = func2str(@(x) x + 1), catch err, disp(err.message); end
try, c = func2str(@(x, y) x.^2 + y'), catch err, disp(err.message); end
try, d = func2str(@() disp('hi')), catch err, disp(err.message); end
try, f = str2func('sin'), catch err, disp(err.message); end
try, g = str2func('@(x) x * 2'), catch err, disp(err.message); end
try, g(4), catch err, disp(err.message); end
try, h = str2func('@(x)x*2'); catch err, disp(err.message); end
try, func2str(h), catch err, disp(err.message); end
try, k = feval('sin', 0), catch err, disp(err.message); end
try, m = feval(@plus, 1, 2), catch err, disp(err.message); end
try, n = feval(@(x) x * 2, 4), catch err, disp(err.message); end
try, p = feval('numel', [1 2 3]), catch err, disp(err.message); end
try, [q1, q2] = feval(@max, [3 9 4]), catch err, disp(err.message); end
try, r = func2str(str2func('@(x) x+1')), catch err, disp(err.message); end
try, s = class(str2func('sin')), catch err, disp(err.message); end
try, t = is_function_handle(@sin), catch err, disp(err.message); end
try, u = is_function_handle('sin'), catch err, disp(err.message); end
try, v = is_function_handle({@sin}), catch err, disp(err.message); end
try, w = func2str(@(varargin) numel(varargin)), catch err, disp(err.message); end
try, x = func2str(@(x) x(1, :)), catch err, disp(err.message); end
try, y = func2str(@(x) [x; x]), catch err, disp(err.message); end
try, z = func2str(@(x) {x, "s", 's'}), catch err, disp(err.message); end
try, a2 = 5; func2str(@(x) x + a2), catch err, disp(err.message); end
try, f2 = str2func('@(x) x + a2'); f2(1), catch err, disp(err.message); end
try, str2func('plus')(1, 2), catch err, disp(err.message); end
try, feval('plus', 1, 2), catch err, disp(err.message); end
try, feval("feval", "numel", [1 2]), catch err, disp(err.message); end
try, func2str(@(x) x.a.b(2){3}), catch err, disp(err.message); end
try, func2str(@(x) -x.^2'), catch err, disp(err.message); end
try, func2str(@(x) !x == ~x), catch err, disp(err.message); end
try, func2str(@(x) x(end)), catch err, disp(err.message); end
try, func2str(@(x) 1e3 + 0.5), catch err, disp(err.message); end
try, func2str(@(x) [1,2;3,4]), catch err, disp(err.message); end
try, func2str(@(x) x&&1||0), catch err, disp(err.message); end
try, func2str(@sin)(1), catch err, disp(err.message); end
try, length(func2str(@(x)x)), catch err, disp(err.message); end
try, isequal(func2str(@(x)x+1), func2str(@(x) x + 1)), catch err, disp(err.message); end
printf("done\n");
