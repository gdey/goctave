% fliplr/flipud/transpose on strings, cells and structs
a = fliplr('hello')
b = flipud('hello')
c = flipud(['ab'; 'cd'])
d = fliplr(['ab'; 'cd'])
f = fliplr({1, 'a', [2 3]})
g = flipud({1; 'a'})
h = fliplr({1, 2; 3, 4})
k = {1, 'a'}'
m = 'abc'.'
try, n = fliplr(struct('a', {1, 2, 3})); catch err, disp(err.message); end
try, n(1).a, catch err, disp(err.message); end
try, p = fliplr([]), catch err, disp(err.message); end
try, q = fliplr(5), catch err, disp(err.message); end
try, r = flipud(1:3), catch err, disp(err.message); end
try, s = fliplr((1:3)'), catch err, disp(err.message); end
try, t = fliplr(ones(2, 2, 2)), catch err, disp(err.message); end
try, u = flipud(true(1, 2)), catch err, disp(err.message); end
try, v = fliplr(int8([1 2 3])), catch err, disp(err.message); end
try, w = rot90('ab'), catch err, disp(err.message); end
try, x = circshift('abcd', -1), catch err, disp(err.message); end
try, y = flip('abc', 2), catch err, disp(err.message); end
try, z = fliplr(1:0), catch err, disp(err.message); end
try, size(fliplr(zeros(0, 3))), catch err, disp(err.message); end
try, struct('a', {1, 2})', catch err, disp(err.message); end
try, size(struct('a', {1, 2})'), catch err, disp(err.message); end
try, {1, 2; 3, 4}.', catch err, disp(err.message); end
try, eval('@sin'''), catch err, disp(err.message); end
try, (1:3)'', catch err, disp(err.message); end
printf("done\n");
