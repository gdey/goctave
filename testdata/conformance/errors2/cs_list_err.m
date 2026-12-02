% comma-separated list misuse
c = {1, 2, 3};
try, [a, b] = c{:}, catch err, disp(err.message); end
d = {1};
try, [a, b] = d{:}, catch err, disp(err.message); disp(err.identifier); end
try, x = c{:}, catch err, disp(err.message); disp(err.identifier); end
s = struct('f', {1, 2});
try, x = s.f, catch err, disp(err.message); end
try, y = [s.f] + c{:}, catch err, disp(err.message); end
try, z = c{:} + 1, catch err, disp(err.message); end
try, if c{:}, disp('yes'); end, catch err, disp(err.message); end
e = {};
try, x = e{:}, catch err, disp(err.message); end
try, x = 1 + e{:}, catch err, disp(err.message); end
try, numel(c{:}), catch err, disp(err.message); end
try, [a, b, cc, dd] = c{:}, catch err, disp(err.message); end
try, s.f = 5, catch err, disp(err.message); end
try, [s.f] = deal(1, 2, 3), catch err, disp(err.message); end
try, [c{1:2}] = deal(1, 2, 3), catch err, disp(err.message); end
try, x = {c{:}}{4}, catch err, disp(err.message); end
try, sin(c{:}), catch err, disp(err.message); end
try, sin(e{:}), catch err, disp(err.message); end
try, q = [c{:}](5), catch err, disp(err.message); end
printf("done\n");
