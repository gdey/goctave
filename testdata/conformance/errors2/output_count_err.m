% asking for more outputs than a function produces
1;
function r = oc_one()
  r = 1;
end
function varargout = oc_var(n)
  for k = 1:n
    varargout{k} = k;
  end
end
function [a, b] = oc_partial()
  a = 1;
end
try, [a, b] = oc_one(), catch err, disp(err.message); disp(err.identifier); end
try, [a, b] = oc_var(1), catch err, disp(err.message); disp(err.identifier); end
try, [a, b, c] = oc_var(2), catch err, disp(err.message); end
[a, b] = oc_var(3)
try, [a, b] = oc_partial(), catch err, disp(err.message); disp(err.identifier); end
a = oc_partial()
try, [a, b] = numel([1 2 3]), catch err, disp(err.message); end
try, [a, b] = 5, catch err, disp(err.message); end
try, [a, b] = [1 2], catch err, disp(err.message); end
try, [a, b] = deal(1), catch err, disp(err.message); end
try, [a, b] = deal(1, 2, 3), catch err, disp(err.message); end
try, [a, b] = strrep('abc', 'a', 'b'), catch err, disp(err.message); end
try, [a, b] = zeros(2), catch err, disp(err.message); end
h = @(x) x;
try, [a, b] = h(1), catch err, disp(err.message); end
try, [a, b] = feval(@oc_one), catch err, disp(err.message); end
try, [a, b] = cellfun(@(x) x, {1, 2}), catch err, disp(err.message); end
try, x = oc_var(0), catch err, disp(err.message); end
printf("done\n");
