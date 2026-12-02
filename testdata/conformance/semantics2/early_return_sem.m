% return statements and outputs left unset
1;
function r = er_guard(x)
  r = -1;
  if x < 0
    return;
  end
  r = sqrt(x);
end
function [a, b] = er_partial(flag)
  a = 1;
  if flag
    return;
  end
  b = 2;
end
function r = er_loop()
  r = 0;
  for k = 1:10
    for j = 1:10
      if k * j == 12
        r = [k j];
        return;
      end
    end
  end
end
function er_noout(x)
  if x, return; end
  disp('not returned early');
end
function r = er_unset(x)
  if x
    return;
  end
  r = 1;
end
a = er_guard(-4)
b = er_guard(16)
[p, q] = er_partial(false)
p = er_partial(true)
try, [p, q] = er_partial(true), catch err, disp(err.message); end
c = er_loop()
er_noout(true);
er_noout(false);
try, d = er_unset(true), catch err, disp(err.message); end
d = er_unset(false)
try, er_unset(true), catch err, disp(err.message); end
try, er_unset(true); catch err, disp(err.message); end
disp('statement call with unset output is fine');
try, x = 1 + er_unset(true), catch err, disp(err.message); end
try, cellfun(@er_unset, {true}), catch err, disp(err.message); end
try, cellfun(@er_unset, {false}), catch err, disp(err.message); end
f = @() er_unset(true);
try, f(), catch err, disp(err.message); end
try, y = f(), catch err, disp(err.message); end
return_free = 1;
if return_free
  disp('before script-level end');
end
printf("done\n");
