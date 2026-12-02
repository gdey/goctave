% Inf, NaN, NA, pi, e, i with size and class arguments
a = Inf(2, 3)
b = NaN(2)
c = NA(1, 2)
d = pi(1, 2)
f = Inf(1, 0)
g = size(NaN(0, 3))
try, h = e(1, 2), catch err, disp(err.message); end
try, k = i(2), catch err, disp(err.message); end
try, m = j(1, 2), catch err, disp(err.message); end
try, n = Inf(2, 'single'), catch err, disp(err.message); end
try, class(Inf(2, 'single')), catch err, disp(err.message); end
try, p = NaN(1, 2, 'single'), catch err, disp(err.message); end
try, q = pi('single'), catch err, disp(err.message); end
try, class(pi('single')), catch err, disp(err.message); end
try, r = Inf([2 2]), catch err, disp(err.message); end
try, s = NaN(2, 'int8'), catch err, disp(err.message); end
try, t = pi(2, 2), catch err, disp(err.message); end
try, u = Inf('int8'), catch err, disp(err.message); end
try, v = I, catch err, disp(err.message); end
try, w = J, catch err, disp(err.message); end
try, x = Inf(-1), catch err, disp(err.message); end
try, y = NaN(1.5), catch err, disp(err.message); end
try, z = e(2, 'single'), catch err, disp(err.message); end
try, inf(1, 2), catch err, disp(err.message); end
try, nan(1, 2), catch err, disp(err.message); end
try, Inf == inf, catch err, disp(err.message); end
try, isna(NA(2)), catch err, disp(err.message); end
try, class(NA), catch err, disp(err.message); end
try, NA('single'), catch err, disp(err.message); end
try, pi(0), catch err, disp(err.message); end
try, size(pi(0, 3)), catch err, disp(err.message); end
try, ones(2)(:)' * pi, catch err, disp(err.message); end
try, eps(2, 2), catch err, disp(err.message); end
try, i * i, catch err, disp(err.message); end
try, 2i * 2j, catch err, disp(err.message); end
try, 1e3i, catch err, disp(err.message); end
try, Inf - Inf, catch err, disp(err.message); end
try, Inf * 0, catch err, disp(err.message); end
try, NaN == NaN, catch err, disp(err.message); end
try, NaN != NaN, catch err, disp(err.message); end
try, NA == NA, catch err, disp(err.message); end
try, isnan(NA), catch err, disp(err.message); end
try, Inf > realmax, catch err, disp(err.message); end
try, -Inf < -realmax, catch err, disp(err.message); end
printf("done\n");
