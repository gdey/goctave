% shapes after deleting elements from rows, columns, matrices, cells
try, row = 1:5; row(2) = [], catch err, disp(err.message); end
try, col = (1:5)'; col(2) = [], catch err, disp(err.message); end
try, M = magic(3); M(2) = [], catch err, disp(err.message); end
try, M = magic(3); M(:, 2) = [], catch err, disp(err.message); end
try, M = magic(3); M(2, :) = [], catch err, disp(err.message); end
try, M = magic(3); M([1 3], :) = [], catch err, disp(err.message); end
try, M = magic(3); M(:) = [], catch err, disp(err.message); end
try, M = magic(3); M(:, :) = [], catch err, disp(err.message); end
try, M = magic(3); M(:, 1:3) = [], catch err, disp(err.message); end
size(M)
try, M = magic(3); M(1:3, :) = [], catch err, disp(err.message); end
size(M)
try, M = magic(3); M([]) = [], catch err, disp(err.message); end
try, row = 1:5; row([]) = [], catch err, disp(err.message); end
try, row = 1:5; row(:) = [], catch err, disp(err.message); end
size(row)
try, row = 1:5; row(1:5) = [], catch err, disp(err.message); end
size(row)
try, col = (1:5)'; col(1:5) = [], catch err, disp(err.message); end
size(col)
try, s = 5; s(1) = [], catch err, disp(err.message); end
size(s)
try, c = {1, 2, 3}; c(2) = [], catch err, disp(err.message); end
c = {1; 2; 3}; c(2) = []
c = {1, 2; 3, 4}; c(1, :) = []
c = {1, 2, 3}; c{2} = []
try, str = 'hello'; str([1 5]) = [], catch err, disp(err.message); end
try, str = 'hello'; str(:) = [], catch err, disp(err.message); end
size(str)
st = struct('a', {1, 2, 3}); st(2) = [];
size(st)
[st.a]
try, b = true(1, 4); b(2) = [], catch err, disp(err.message); end
try, k = int8(1:4); k(end) = [], catch err, disp(err.message); end
class(k)
try, row = 1:5; row(logical([1 0 0 0 1])) = [], catch err, disp(err.message); end
try, row = 1:5; row(row > 2) = [], catch err, disp(err.message); end
try, M = magic(3); M(M > 5) = [], catch err, disp(err.message); end
try, M = magic(3); M(1, 1) = [], catch err, disp(err.message); end
try, M = magic(3); M(:, :, 1) = [], catch err, disp(err.message); end
try, M = ones(2, 2, 2); M(:, :, 1) = []; size(M), catch err, disp(err.message); end
try, M = ones(2, 2, 2); M(1, :, :) = []; size(M), catch err, disp(err.message); end
printf("done\n");
