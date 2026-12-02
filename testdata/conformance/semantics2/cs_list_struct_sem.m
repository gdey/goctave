% comma-separated lists from struct array fields
s = struct('f', {1, 2, 3}, 'g', {'a', 'bb', 'ccc'});
s.f
v = [s.f]
w = {s.g}
[s.f] = deal(0);
[s.f]
[s.f] = deal(7, 8, 9);
[s.f]
t = s(2:3);
[t.f]
x = [s.g]
[a, b, c] = s.f
n = numel([s.f])
vals = {10, 20, 30};
[s.f] = vals{:};
[s.f]
try, m = max(s.f), catch err, disp(err.message); end
try, y = s.f, catch err, disp(err.message); end
try, z = [s.f; s.f], catch err, disp(err.message); end
try, [s.h] = deal('new'); fieldnames(s)', catch err, disp(err.message); end
try, [s(1:2).f] = deal(-1); [s.f], catch err, disp(err.message); end
try, {s([1 3]).g}, catch err, disp(err.message); end
try, r = struct('k', {[1 2], [3 4 5]}); [r.k], catch err, disp(err.message); end
try, r = struct('k', {[1 2], [3; 4]}); [r.k], catch err, disp(err.message); end
try, e = struct('f', {}); [e.f], catch err, disp(err.message); end
try, e = struct('f', {}); {e.f}, catch err, disp(err.message); end
try, numel(s(2).g), catch err, disp(err.message); end
try, s(2).g(end), catch err, disp(err.message); end
try, arrayfun(@(q) numel(q.g), s), catch err, disp(err.message); end
printf("done\n");
