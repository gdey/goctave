% sub2ind and ind2sub forms
try, a = sub2ind([2 3], 2, 3), catch err, disp(err.message); end
try, b = sub2ind([2 3], [1 2], [1 3]), catch err, disp(err.message); end
try, c = sub2ind([2 3 4], 2, 3, 4), catch err, disp(err.message); end
try, d = sub2ind([2 3], 3, 1), catch err, disp(err.message); end
try, f = sub2ind([2 3], 1, 4), catch err, disp(err.message); end
try, g = sub2ind([2 3], 0, 1), catch err, disp(err.message); end
try, h = sub2ind([2 3], 1.5, 1), catch err, disp(err.message); end
try, k = sub2ind([2 3], 2), catch err, disp(err.message); end
try, m = sub2ind([2 3], 1, 1, 1), catch err, disp(err.message); end
try, n = sub2ind([2 3], 1, 1, 2), catch err, disp(err.message); end
try, p = sub2ind([2 3], [1 2], 1), catch err, disp(err.message); end
try, q = sub2ind([2 3], [1 2], [1 2 3]), catch err, disp(err.message); end
try, [r, c2] = ind2sub([2 3], 5), catch err, disp(err.message); end
try, [r, c2] = ind2sub([2 3], [1 2 6]), catch err, disp(err.message); end
try, [r, c2, p2] = ind2sub([2 3 4], 24), catch err, disp(err.message); end
try, r1 = ind2sub([2 3], 5), catch err, disp(err.message); end
try, [r, c2] = ind2sub([2 3], 7), catch err, disp(err.message); end
try, [r, c2] = ind2sub([2 3], 0), catch err, disp(err.message); end
try, [r, c2] = ind2sub([2 3 4], 24), catch err, disp(err.message); end
try, [r, c2, p2] = ind2sub([2 3], 5), catch err, disp(err.message); end
try, [r, c2] = ind2sub([2 3], [1 2; 3 4]), catch err, disp(err.message); end
try, [r, c2] = ind2sub(6, 5), catch err, disp(err.message); end
try, sub2ind(6, 5), catch err, disp(err.message); end
try, sub2ind([2 3], [1; 2], [1; 3]), catch err, disp(err.message); end
try, [r, c2] = ind2sub([2 3], []), catch err, disp(err.message); end
try, sub2ind([2 3], [], []), catch err, disp(err.message); end
try, class(sub2ind([2 3], 1, 1)), catch err, disp(err.message); end
try, sub2ind([2 3], int8(2), int8(3)), catch err, disp(err.message); end
try, [r, c2] = ind2sub([0 3], 1), catch err, disp(err.message); end
printf("done\n");
