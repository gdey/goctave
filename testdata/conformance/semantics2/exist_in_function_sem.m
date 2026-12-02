% exist, isargout, nargin checks and variable scope inside functions
1;
function r = ef_scope(a, b)
  r = [exist('a', 'var'), exist('b', 'var'), exist('c', 'var'), exist('outer_var', 'var')];
end
function r = ef_isempty_arg(a, b)
  if nargin < 2 || isempty(b)
    b = 'default';
  end
  r = b;
end
function varargout = ef_isargout()
  for k = 1:max(nargout, 1)
    varargout{k} = isargout(k);
  end
end
function r = ef_locals()
  x = 1; y = 2;
  r = numel(who());
end
function r = ef_ans()
  5;
  r = ans;
end
outer_var = 1;
r1 = ef_scope(1, 2)
r2 = ef_scope(1)
r3 = ef_scope()
r4 = ef_isempty_arg(1)
r5 = ef_isempty_arg(1, [])
r6 = ef_isempty_arg(1, 'given')
try, [a, b] = ef_isargout(), catch err, disp(err.message); end
try, [~, b] = ef_isargout(), catch err, disp(err.message); end
try, [a, ~] = ef_isargout(), catch err, disp(err.message); end
try, a = ef_isargout(), catch err, disp(err.message); end
try, ef_isargout(), catch err, disp(err.message); end
try, r7 = ef_locals(), catch err, disp(err.message); end
r8 = ef_ans()
ans_before = 77;
77;
r9 = ef_ans();
ans
r10 = exist('ef_scope')
r11 = exist('outer_var')
r12 = exist('r1', 'var')
try, r13 = ef_scope(1, 2, 3), catch err, disp(err.message); end
x = 10;
function r = ef_shadow(x)
  x = x + 1;
  r = x;
end
r14 = ef_shadow(x)
x
printf("done\n");
