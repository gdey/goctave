% circshift, flip, fliplr, flipud with dims
a = circshift(1:5, 1)
b = circshift(1:5, -2)
c = circshift([1 2; 3 4; 5 6], 1)
d = circshift([1 2; 3 4; 5 6], 1, 2)
f = circshift([1 2 3; 4 5 6], [1 1])
g = circshift('abcde', 2)
h = flip(1:4)
k = flip([1 2; 3 4])
m = flip([1 2; 3 4], 2)
n = fliplr([1 2 3; 4 5 6])
p = flipud([1 2 3; 4 5 6])
try, q = circshift(1:5, 7), catch err, disp(err.message); end
try, r = circshift([], 1), catch err, disp(err.message); end
try, s = circshift({1, 2, 3}, 1), catch err, disp(err.message); end
try, t = flip('abc'), catch err, disp(err.message); end
try, u = flip({1, 'a', [2 3]}), catch err, disp(err.message); end
try, v = flip([1; 2; 3]), catch err, disp(err.message); end
try, w = flip(1:3, 1), catch err, disp(err.message); end
try, x = flip(1:3, 3), catch err, disp(err.message); end
try, y = circshift([1 2; 3 4], 1, 3), catch err, disp(err.message); end
try, z = circshift(1:5, 1.5), catch err, disp(err.message); end
printf("done\n");
