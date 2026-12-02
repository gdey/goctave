% nested anonymous functions and varargin handles
f1 = @(x) @(y) x + y
g = f1(3)
g(4)
f2 = @(varargin) numel(varargin)
f2(1, 2, 3)
f3 = @(f, x) f(f(x))
f4 = @(x) cellfun(@(y) y * 2, x)
f5 = @(x) feval(@sin, x)
f6 = @(varargin) varargin
f6(1, 'a')
f7 = @(x, varargin) numel(varargin)
f8 = @(~, y) y
printf("done\n");
