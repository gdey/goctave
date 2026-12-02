% nnz, numel of masks, cumsum on logical, counting idioms
a = nnz([1 0 2 0])
b = nnz([])
c = nnz(zeros(3))
d = nnz([1 2; 0 4])
try, f = nnz('a b'), catch err, disp(err.message); end
g = nnz([true false true])
h = cumsum([true true false true])
k = class(cumsum([true true false true]))
m = sum([1 0 2 0] != 0)
n = numel(find([1 0 2 0]))
p = sum(true(3))
q = sum(sum(true(3)))
r = nnz(NaN)
try, s = nnz({1, 0}), catch err, disp(err.message); end
try, t = nnz(1i), catch err, disp(err.message); end
try, u = nnz(int8([0 1 2])), catch err, disp(err.message); end
try, v = nnz(ones(2, 2, 2)), catch err, disp(err.message); end
try, w = nnz(), catch err, disp(err.message); end
try, x = nnz([1 0], 1), catch err, disp(err.message); end
try, y = sum([1 2 3] > 1), catch err, disp(err.message); end
try, z = mean([1 2 3] > 1), catch err, disp(err.message); end
try, class(sum([1 2 3] > 1)), catch err, disp(err.message); end
try, any([1 2 3] > 2) + all([1 2 3] > 0), catch err, disp(err.message); end
try, cumsum([1 2 3] > 1), catch err, disp(err.message); end
try, diff([false true true false]), catch err, disp(err.message); end
try, prod([true true false]), catch err, disp(err.message); end
try, numel(nonzeros([1 0 2 0])), catch err, disp(err.message); end
try, nonzeros([1 0; 0 2]), catch err, disp(err.message); end
try, nonzeros([]), catch err, disp(err.message); end
try, nzmax([1 0 2]), catch err, disp(err.message); end
try, floor(int8(5)), catch err, disp(err.message); end
try, fix(uint8(7)), catch err, disp(err.message); end
printf("done\n");
