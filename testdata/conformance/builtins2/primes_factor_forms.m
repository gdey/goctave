% primes, isprime, factor
a = primes(30)
b = primes(2)
c = primes(1)
d = primes(0)
f = isprime([0 1 2 3 4 5 97 100])
g = factor(60)
[p, n] = factor(60)
h = factor(97)
k = factor(1)
m = isprime(2^31 - 1)
try, q = factor(0), catch err, disp(err.message); end
try, r = factor(-6), catch err, disp(err.message); end
try, s = factor(6.5), catch err, disp(err.message); end
try, t = isprime(-3), catch err, disp(err.message); end
try, u = isprime(2.5), catch err, disp(err.message); end
try, v = primes(-5), catch err, disp(err.message); end
try, w = primes(10.5), catch err, disp(err.message); end
try, x = class(primes(10)), catch err, disp(err.message); end
try, y = factor(uint8(60)), catch err, disp(err.message); end
try, class(factor(uint8(60))), catch err, disp(err.message); end
try, z = isprime(uint8(7)), catch err, disp(err.message); end
try, factor(2^40), catch err, disp(err.message); end
try, numel(primes(100)), catch err, disp(err.message); end
try, primes(30)(end), catch err, disp(err.message); end
try, isprime([2 3; 4 5]), catch err, disp(err.message); end
try, factor([6 8]), catch err, disp(err.message); end
printf("done\n");
