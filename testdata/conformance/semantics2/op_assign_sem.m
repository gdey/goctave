% compound assignment operators on scalars and matrices
x = 5;
x += 2
x -= 1
x *= 3
x /= 4
try, eval('x ^= 2'), catch err, disp(err.message); end
m = [1 2; 3 4];
m += 1
m -= [1 1; 1 1]
m *= 2
m *= [1 0; 0 1]
m /= 2
try, eval('m .*= 2'), catch err, disp(err.message); end
try, eval('m ./= 2'), catch err, disp(err.message); end
try, eval('m .^= 2'), catch err, disp(err.message); end
b = true;
try, eval('b |= false'), catch err, disp(err.message); end
try, eval('b &= false'), catch err, disp(err.message); end
try, eval('b ||= true'), catch err, disp(err.message); end
v = [1 2 3];
v(2) += 10
v(end) *= 2
v([1 3]) -= 1
s.n = 1;
s.n += 5
c = {1, 2};
c{2} += 1
k = int8(100);
k += 100
k -= 300
str = 'ab';
str += 1
try, eval('undefined_q += 1'), catch err, disp(err.message); end
try, eval('v(5) += 1'), catch err, disp(err.message); end
t = 1;
try, eval('t += t += 1'), catch err, disp(err.message); end
printf("done\n");
