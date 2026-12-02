% mean and median on vectors, matrices, dims and odd inputs
A = [1 2 3; 4 5 9];
a = mean(A)
b = mean(A, 2)
c = mean(A(:))
d = median(A)
f = median(A, 2)
g = median([3 1 2])
h = median([4 1 3 2])
k = mean([1 2 3 4])
m = mean([1; 2; 3])
n = median([1 NaN 3])
p = mean([1 NaN 3])
q = median([1 Inf 3])
try, r = mean([]), catch err, disp(err.message); end
try, s = median([]), catch err, disp(err.message); end
try, t = mean(zeros(0, 3)), catch err, disp(err.message); end
try, u = median(zeros(0, 3)), catch err, disp(err.message); end
try, v = mean(zeros(3, 0)), catch err, disp(err.message); end
try, w = mean(5), catch err, disp(err.message); end
try, x = median(5), catch err, disp(err.message); end
try, y = mean(A, 3), catch err, disp(err.message); end
try, z = median(A, 3), catch err, disp(err.message); end
try, mean([1 2; 3 4], 'all'), catch err, disp(err.message); end
try, mean(A, 'g'), catch err, disp(err.message); end
try, mean(int8([100 100 100])), catch err, disp(err.message); end
try, class(mean(int8([100 100 100]))), catch err, disp(err.message); end
try, median(int8([1 2 4 9])), catch err, disp(err.message); end
try, class(median(int8([1 2 4 9]))), catch err, disp(err.message); end
try, median([true false true]), catch err, disp(err.message); end
try, median('abc'), catch err, disp(err.message); end
try, mean({1}), catch err, disp(err.message); end
try, median([1 2; 3 4]), catch err, disp(err.message); end
try, mean([Inf -Inf]), catch err, disp(err.message); end
try, median(single([1 2 3 4])), catch err, disp(err.message); end
try, mean([1+1i 3-1i]), catch err, disp(err.message); end
printf("done\n");
