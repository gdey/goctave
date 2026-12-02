% eye and cell constructors with unusual arguments
a = eye(2, 3)
b = eye([2 3])
try, c = eye(2, 'int8'), catch err, disp(err.message); end
try, d = eye(3, 2, 'single'), catch err, disp(err.message); end
try, f = eye(0), catch err, disp(err.message); end
try, g = eye(-1), catch err, disp(err.message); end
try, h = eye(2, 2, 2), catch err, disp(err.message); end
try, k = eye(1.5), catch err, disp(err.message); end
try, class(eye(2, 'uint8')), catch err, disp(err.message); end
m = cell(2, 3)
n = cell([2 3])
p = cell(0)
q = cell(1, 0)
try, r = cell(2, 2, 2), catch err, disp(err.message); end
try, s = cell(-1, 2), catch err, disp(err.message); end
try, t = cell(1.5), catch err, disp(err.message); end
try, u = cell(2, 'like', 1), catch err, disp(err.message); end
size(cell(3))
size(cell(0, 5))
class(cell(1))
try, v = true(2, 3), catch err, disp(err.message); end
try, w = false(1, 0), catch err, disp(err.message); end
try, x = true([2 2]), catch err, disp(err.message); end
try, y = true(2, 'like', 1), catch err, disp(err.message); end
printf("done\n");
