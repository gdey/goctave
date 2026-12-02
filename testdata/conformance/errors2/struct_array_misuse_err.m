% struct array misuse: field mismatch, cs-list where a value is needed
s = struct('a', {1, 2});
try, s(3) = struct('b', 1), catch err, disp(err.message); end
try, s(2) = 5, catch err, disp(err.message); end
try, s(2) = {1}, catch err, disp(err.message); end
try, t = [s, struct('a', 1, 'b', 2)], catch err, disp(err.message); end
try, x = s.a + 1, catch err, disp(err.message); end
try, x = [s.a] + 1, catch err, disp(err.message); end
try, if s.a, disp('y'); end, catch err, disp(err.message); end
try, s.a = 5, catch err, disp(err.message); end
try, s.a(2) = 5, catch err, disp(err.message); end
try, s(1:2).a = 5, catch err, disp(err.message); end
try, x = s(3).a, catch err, disp(err.message); end
try, s(1).a.b = 1, catch err, disp(err.message); end
try, numel(s.a), catch err, disp(err.message); end
try, disp(s.a), catch err, disp(err.message); end
try, x = {s.a}, catch err, disp(err.message); end
try, s(5).a = 9; size(s), catch err, disp(err.message); end
try, isempty(s(4).a), catch err, disp(err.message); end
try, [s.b] = deal(0); fieldnames(s)', catch err, disp(err.message); end
try, x = struct('a', {1, 2}).a, catch err, disp(err.message); end
try, q = s(1); q(2).zz = 1; size(q), catch err, disp(err.message); end
printf("done\n");
