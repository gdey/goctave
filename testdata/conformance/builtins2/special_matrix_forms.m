% hilb, vander, toeplitz, pascal, hankel, rosser-free small matrices
try, a = hilb(3), catch err, disp(err.message); end
try, b = vander([1 2 3]), catch err, disp(err.message); end
try, c = toeplitz([1 2 3]), catch err, disp(err.message); end
try, d = pascal(4), catch err, disp(err.message); end
try, f = hankel([1 2 3]), catch err, disp(err.message); end
try, g = toeplitz([1 2 3], [1 5 6]), catch err, disp(err.message); end
try, h = vander([2 3], 3), catch err, disp(err.message); end
try, k = hilb(1), catch err, disp(err.message); end
try, m = pascal(1), catch err, disp(err.message); end
try, n = invhilb(2), catch err, disp(err.message); end
try, p = hadamard(2), catch err, disp(err.message); end
try, q = hadamard(4), catch err, disp(err.message); end
try, r = rosser()(1, 1:3), catch err, disp(err.message); end
try, s = wilkinson(3), catch err, disp(err.message); end
try, t = compan([1 2 3]), catch err, disp(err.message); end
try, u = hilb(2) * invhilb(2), catch err, disp(err.message); end
try, v = pascal(3, 1), catch err, disp(err.message); end
try, w = toeplitz([1 2 3]'), catch err, disp(err.message); end
try, x = vander([1; 2; 3]), catch err, disp(err.message); end
try, y = hankel([1 2 3], [3 4 5]), catch err, disp(err.message); end
try, z = hilb(0), catch err, disp(err.message); end
try, pascal(0), catch err, disp(err.message); end
try, vander([]), catch err, disp(err.message); end
try, toeplitz(5), catch err, disp(err.message); end
try, pascal(-1), catch err, disp(err.message); end
try, hilb(2.5), catch err, disp(err.message); end
try, gallery('minij', 3), catch err, disp(err.message); end
try, eye(2)(:)', catch err, disp(err.message); end
try, tril(ones(3)), catch err, disp(err.message); end
try, cumsum(eye(3), 2), catch err, disp(err.message); end
try, blkdiag([1 2; 3 4], 5), catch err, disp(err.message); end
try, blkdiag(1, 2, 3), catch err, disp(err.message); end
try, repmat(eye(2), 1, 2), catch err, disp(err.message); end
printf("done\n");
