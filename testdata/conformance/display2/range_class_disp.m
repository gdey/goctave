% ranges of other classes and negative-zero / limits
try, a = single(1):single(4), catch err, disp(err.message); end
try, class(a), catch err, disp(err.message); end
try, b = int8(1):int8(5), catch err, disp(err.message); end
try, class(b), catch err, disp(err.message); end
try, c = 1:int8(3), catch err, disp(err.message); end
try, class(c), catch err, disp(err.message); end
d = 'a':'e'
class(d)
try, f = uint8(250):uint8(255), catch err, disp(err.message); end
g = 0:-0.5:-2
h = -(0:2)
try, k = int8(5):-2:int8(1), catch err, disp(err.message); end
m = 1:1
n = (1:3)(2)
printf("done\n");
