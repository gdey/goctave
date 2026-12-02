% user functions called with too many inputs or outputs
1;
function r = cu_one(a)
  r = a;
end
function cu_none()
end
function [a, b] = cu_two()
  a = 1; b = 2;
end
function r = cu_need(a, b)
  r = a + b;
end
try, cu_one(1, 2), catch err, disp(err.message); disp(err.identifier); end
try, [p, q] = cu_one(1), catch err, disp(err.message); disp(err.identifier); end
try, x = cu_none(), catch err, disp(err.message); end
try, cu_none(1), catch err, disp(err.message); end
try, [p, q, r] = cu_two(), catch err, disp(err.message); end
try, cu_need(1), catch err, disp(err.message); end
try, cu_need(), catch err, disp(err.message); end
try, cu_one(), catch err, disp(err.message); end
f = @(x) x;
try, f(1, 2), catch err, disp(err.message); end
try, f(), catch err, disp(err.message); end
try, [p, q] = f(1), catch err, disp(err.message); end
g = @() 1;
try, g(1), catch err, disp(err.message); end
try, y = 1 + cu_none(), catch err, disp(err.message); end
try, y = [cu_none(), 1], catch err, disp(err.message); end
try, disp(cu_none()), catch err, disp(err.message); end
try, feval(@cu_one, 1, 2), catch err, disp(err.message); end
printf("done\n");
