% reductions on the three empty shapes [] / 0x3 / 3x0
try, sum([], 1), catch err, disp(err.message); end
try, sum([], 2), catch err, disp(err.message); end
try, prod([], 1), catch err, disp(err.message); end
try, prod([], 2), catch err, disp(err.message); end
try, max([], [], 1), catch err, disp(err.message); end
try, max([], [], 2), catch err, disp(err.message); end
try, min(zeros(0, 3), [], 2), catch err, disp(err.message); end
try, min(zeros(3, 0), [], 1), catch err, disp(err.message); end
try, mean([], 1), catch err, disp(err.message); end
try, mean([], 2), catch err, disp(err.message); end
try, any([], 1), catch err, disp(err.message); end
try, any([], 2), catch err, disp(err.message); end
try, all([], 1), catch err, disp(err.message); end
try, all([], 2), catch err, disp(err.message); end
try, cumsum([], 1), catch err, disp(err.message); end
try, cumsum(zeros(3, 0), 2), catch err, disp(err.message); end
try, size(cumsum(zeros(3, 0))), catch err, disp(err.message); end
try, size(cumprod(zeros(0, 3))), catch err, disp(err.message); end
try, sort(zeros(0, 3), 2), catch err, disp(err.message); end
try, size(sort(zeros(0, 3), 2)), catch err, disp(err.message); end
try, numel(find(zeros(0, 3))), catch err, disp(err.message); end
try, size(find(zeros(0, 3))), catch err, disp(err.message); end
try, size(find(zeros(3, 0))), catch err, disp(err.message); end
try, norm([]), catch err, disp(err.message); end
try, dot([], []), catch err, disp(err.message); end
try, size(diff(zeros(3, 0))), catch err, disp(err.message); end
try, size(sum(zeros(2, 0, 3))), catch err, disp(err.message); end
try, size(sum(zeros(2, 0, 3), 2)), catch err, disp(err.message); end
try, size(sum(zeros(0, 2, 3))), catch err, disp(err.message); end
try, sum(zeros(0, 2, 3)), catch err, disp(err.message); end
try, size(prod(zeros(0, 0, 2))), catch err, disp(err.message); end
try, length(zeros(0, 3)), catch err, disp(err.message); end
try, isempty(sum([])), catch err, disp(err.message); end
try, sum([]) + 1, catch err, disp(err.message); end
try, max([]) + 1, catch err, disp(err.message); end
printf("done\n");
