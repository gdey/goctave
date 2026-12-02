% comma-separated lists from cells in calls, matrices and cells
c = {3, 1, 2};
try, m = max(c{:}), catch err, disp(err.message); end
v = [c{:}]
w = {c{:}}
w2 = {c{:}, 4}
v2 = [c{2:3}; c{1:2}]
n = numel(c(:))
printf("%d %d %d\n", c{:});
d = {'%s-%s\n', 'a', 'b'};
printf(d{:});
c{:}
c{2:3}
e = {};
v3 = [e{:}]
w3 = {e{:}}
z = cat(1, c{:})
f = @(varargin) numel(varargin);
f(c{:})
f(c{:}, c{:})
f(e{:})
x = c{1}
[c{:}] = deal(0)
[c{1:2}] = deal(8, 9)
try, numel(c{:}), catch err, disp(err.message); end
try, y = c{:}, catch err, disp(err.message); end
try, size(c{:}), catch err, disp(err.message); end
try, ones(c{1:2}), catch err, disp(err.message); end
g = {1:3, 'abc'};
g{1}(2)
g{2}(end)
try, g{:}(1), catch err, disp(err.message); end
args = {2, 3};
zeros(args{:})
printf("done\n");
