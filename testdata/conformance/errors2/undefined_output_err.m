% output variables left undefined by a function
1;
function y = uo_empty()
end
function y = uo_cond(flag)
  if flag
    y = 1;
  end
end
function [a, b] = uo_second()
  b = 2;
end
function y = uo_ret()
  return;
  y = 1;
end
try, x = uo_empty(), catch err, disp(err.message); disp(err.identifier); end
try, uo_empty(), catch err, disp(err.message); end
try, uo_empty(); disp('statement ok'), catch err, disp(err.message); end
try, x = uo_cond(false), catch err, disp(err.message); end
x = uo_cond(true)
try, x = uo_second(), catch err, disp(err.message); end
try, [p, q] = uo_second(), catch err, disp(err.message); end
try, [~, q] = uo_second(), catch err, disp(err.message); end
try, x = uo_ret(), catch err, disp(err.message); end
try, x = 1 + uo_empty(), catch err, disp(err.message); end
try, x = {uo_empty()}, catch err, disp(err.message); end
try, disp(uo_empty()), catch err, disp(err.message); end
try, x = cellfun(@(v) uo_cond(v), {true, false}), catch err, disp(err.message); end
printf("done\n");
