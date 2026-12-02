% truthiness of conditions in if and while
1;
function tr_check(label, v)
  if v
    printf("%-14s true\n", label);
  else
    printf("%-14s false\n", label);
  end
end
tr_check('[]', []);
tr_check('''a''', 'a');
tr_check('''''', '');
tr_check('[1 1 0]', [1 1 0]);
tr_check('[1 1 1]', [1 1 1]);
tr_check('0.1', 0.1);
tr_check('"false"', "false");
tr_check('-1', -1);
tr_check('zeros(0,3)', zeros(0, 3));
tr_check('[0 0;0 0]', zeros(2));
tr_check('ones(2)', ones(2));
tr_check('eye(2)', eye(2));
tr_check('Inf', Inf);
tr_check('-0', -0);
tr_check('eps', eps);
tr_check('int8(0)', int8(0));
tr_check('single(0)', single(0));
tr_check('true', true);
tr_check('[true false]', [true false]);
tr_check('char(0)', char(0));
tr_check('''0''', '0');
try, tr_check('1i', 1i); catch err, disp(err.message); end
try, tr_check('0i', complex(0, 0)); catch err, disp(err.message); end
tr_check('1:3', 1:3);
tr_check('0:3', 0:3);
tr_check('1:0', 1:0);
tr_check('ones(2,2,2)', ones(2, 2, 2));
try, tr_check('{}', {}); catch err, disp(err.message); end
try, tr_check('{1}', {1}); catch err, disp(err.message); end
try, tr_check('NaN', NaN); catch err, disp(err.message); end
try, tr_check('[1 NaN]', [1 NaN]); catch err, disp(err.message); end
try, tr_check('struct', struct('a', 1)); catch err, disp(err.message); end
try, tr_check('@sin', @sin); catch err, disp(err.message); end
n = 0;
m = [3 2 1];
while m
  m = m - 1;
  n++;
end
printf("while-matrix iterations: %d\n", n);
n = 0;
w = 'ab';
while w
  w(end) = [];
  n++;
end
printf("while-string iterations: %d\n", n);
printf("done\n");
