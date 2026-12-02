% structfun forms
s.a = 1; s.b = 2; s.c = 3;
try, a = structfun(@(x) x * 2, s), catch err, disp(err.message); end
try, b = structfun(@(x) x * 2, s, 'UniformOutput', false), catch err, disp(err.message); end
try, c = structfun(@(x) x > 1, s), catch err, disp(err.message); end
try, d = structfun(@numel, struct('p', 'abc', 'q', [1 2])), catch err, disp(err.message); end
try, f = structfun(@(x) class(x), struct('p', 'abc', 'q', [1 2]), 'UniformOutput', false), catch err, disp(err.message); end
try, g = structfun(@(x) x, struct()), catch err, disp(err.message); end
try, h = structfun(@(x) x, struct(), 'UniformOutput', false), catch err, disp(err.message); end
try, k = structfun(@(x) [x x], s), catch err, disp(err.message); end
try, [m, n] = structfun(@(x) deal(x, -x), s), catch err, disp(err.message); end
try, p = structfun(@(x) x, struct('a', {1, 2})), catch err, disp(err.message); end
try, q = structfun(@(x) x, 5), catch err, disp(err.message); end
try, r = structfun(@upper, struct('p', 'abc', 'q', 'de'), 'UniformOutput', false), catch err, disp(err.message); end
try, size(structfun(@(x) x, s)), catch err, disp(err.message); end
try, structfun(@(x) printf("%d\n", x), s), catch err, disp(err.message); end
try, t = structfun(@(x) x, s, 'ErrorHandler', @(e, varargin) -1), catch err, disp(err.message); end
try, u = structfun(@(x) error('bad'), s, 'ErrorHandler', @(e, varargin) -1), catch err, disp(err.message); end
try, v = cellfun(@(f) s.(f), fieldnames(s)), catch err, disp(err.message); end
try, w = cellfun(@(f) s.(f), fieldnames(s)'), catch err, disp(err.message); end
printf("done\n");
