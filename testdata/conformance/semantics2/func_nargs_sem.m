% nargin and nargout inside functions under different call forms
1;
function varargout = fn_report(varargin)
  printf("nargin=%d nargout=%d\n", nargin, nargout);
  for k = 1:nargout
    varargout{k} = k;
  end
end
function r = fn_one(a, b, c)
  r = nargin;
end
fn_report();
fn_report(1, 2);
x = fn_report(1);
[x, y] = fn_report();
[x, y, z] = fn_report(1, 2, 3);
c = {fn_report()};
v = [fn_report(), fn_report()];
disp(fn_report());
fn_report(fn_report());
s.f = fn_report();
q = fn_report() + 1;
if fn_report(), end
cellfun(@fn_report, {1, 2});
w = cellfun(@fn_report, {1, 2});
[~, t] = fn_report();
try, eval('[~] = fn_report();'), catch err, disp(err.message); end
h = @fn_report;
h();
x = h();
g = @() fn_report();
g();
x = g();
try, fn_report(1){1}; catch err, disp(err.message); end
fn_report
a = fn_one()
b = fn_one(1)
d = fn_one(1, 2, 3)
try, fn_one(1, 2, 3, 4), catch err, disp(err.message); end
args = {1, 2};
f = fn_one(args{:})
m = fn_one([], [])
printf("done\n");
