% permute, ipermute, squeeze, shiftdim
A = reshape(1:6, 1, 2, 3);
size(permute(A, [3 2 1]))
B = permute(A, [2 3 1])
C = squeeze(A)
D = squeeze(ones(1, 1, 3))
E = squeeze(ones(1, 3))
F = squeeze(ones(3, 1))
G = permute([1 2; 3 4], [2 1])
try, H = permute([1 2 3], [3 1 2]), catch err, disp(err.message); end
try, size(permute([1 2 3], [3 1 2])), catch err, disp(err.message); end
try, K = permute([1 2 3], [1 1]), catch err, disp(err.message); end
try, L = permute([1 2 3], [1]), catch err, disp(err.message); end
try, M = ipermute(permute(A, [3 1 2]), [3 1 2]); catch err, disp(err.message); end
try, isequal(M, A), catch err, disp(err.message); end
try, size(squeeze(ones(2, 1, 3))), catch err, disp(err.message); end
try, size(squeeze(ones(1, 1, 1))), catch err, disp(err.message); end
try, size(squeeze(zeros(1, 0, 3))), catch err, disp(err.message); end
try, N = shiftdim(A), catch err, disp(err.message); end
try, size(shiftdim(A, 1)), catch err, disp(err.message); end
try, P = permute({1, 2; 3, 4}, [2 1]), catch err, disp(err.message); end
try, Q = squeeze({1}), catch err, disp(err.message); end
try, size(permute(zeros(2, 3), [1 2 3])), catch err, disp(err.message); end
printf("done\n");
