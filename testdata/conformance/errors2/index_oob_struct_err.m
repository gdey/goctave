% out of bound and bad field access on structs
s = struct('a', {1, 2, 3});
try, s(4), catch err, disp(err.message); disp(err.identifier); end
try, s(4).a, catch err, disp(err.message); end
try, s(0), catch err, disp(err.message); end
try, s(1).b, catch err, disp(err.message); end
try, s.b, catch err, disp(err.message); end
try, x = s.a; catch err, disp(err.message); end
try, x = s(2:3).a; catch err, disp(err.message); end
t.v = [1 2 3];
try, t.v(4), catch err, disp(err.message); end
try, t.w, catch err, disp(err.message); end
try, t(2), catch err, disp(err.message); end
try, t(2).v, catch err, disp(err.message); end
try, t.v.x, catch err, disp(err.message); end
try, t.v{1}, catch err, disp(err.message); end
try, getfield(t, 'nope'), catch err, disp(err.message); end
try, t.('no such'), catch err, disp(err.message); end
try, rmfield(t, 'nope'), catch err, disp(err.message); end
printf("done\n");
