% print_usage and nargin checks inside user functions
1;
function r = pu_fn(a, b)
  if nargin != 2
    print_usage();
  end
  r = a + b;
end
function r = pu_chk(varargin)
  narginchk(1, 2);
  r = nargin;
end
function r = pu_out(a)
  nargoutchk(1, 1);
  r = a;
end
try, pu_fn(1), catch err, disp(err.message); disp(err.identifier); end
try, pu_fn(1, 2), catch err, disp(err.message); end
try, pu_chk(), catch err, disp(err.message); disp(err.identifier); end
try, pu_chk(1, 2, 3), catch err, disp(err.message); disp(err.identifier); end
try, pu_chk(1), catch err, disp(err.message); end
try, pu_out(1), catch err, disp(err.message); disp(err.identifier); end
try, x = pu_out(1), catch err, disp(err.message); end
try, print_usage(), catch err, disp(err.message); end
try, narginchk(1), catch err, disp(err.message); end
try, validatestring('z', {'apple', 'pear'}), catch err, disp(err.message); end
try, validatestring('p', {'apple', 'pear'}), catch err, disp(err.message); end
try, validatestring('a', {'apple', 'apricot'}), catch err, disp(err.message); end
printf("done\n");
