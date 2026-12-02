% varargout: partial filling and interaction with named outputs
1;
function varargout = vo_n(n)
  for k = 1:n
    varargout{k} = k * 10;
  end
end
function [a, varargout] = vo_mixed(n)
  a = 'first';
  for k = 1:n
    varargout{k} = k;
  end
end
function varargout = vo_none()
end
function varargout = vo_set()
  varargout = {1, 2, 3};
end
a = vo_n(1)
[a, b] = vo_n(2)
[a, b] = vo_n(3)
a = vo_n(3)
try, [a, b] = vo_n(1), catch err, disp(err.message); end
try, a = vo_n(0), catch err, disp(err.message); end
vo_n(0);
try, vo_n(1), catch err, disp(err.message); end
try, vo_n(2), catch err, disp(err.message); end
[p, q] = vo_mixed(1)
p = vo_mixed(0)
[p, q, r] = vo_mixed(5)
try, [p, q, r] = vo_mixed(1), catch err, disp(err.message); end
vo_none();
try, x = vo_none(), catch err, disp(err.message); end
[x, y, z] = vo_set()
x = vo_set()
try, [x, y, z, w] = vo_set(), catch err, disp(err.message); end
c = cell(1, 2);
[c{:}] = vo_n(2)
c2 = {vo_n(3)}
v = [vo_n(1), vo_n(1)]
printf("done\n");
