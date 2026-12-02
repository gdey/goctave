% shape predicates over a list of sample values
vals = {5, [1 2 3], [1; 2; 3], [1 2; 3 4], [], zeros(1, 0), zeros(0, 1), zeros(0, 3), ones(2, 2, 2), 'abc', {1, 2}, ones(1, 1, 3), ones(3, 3)};
names = {'isscalar', 'isvector', 'isrow', 'iscolumn', 'ismatrix', 'issquare', 'isempty', 'isnumeric'};
for k = 1:numel(names)
  nm = names{k};
  try
    r = cellfun(@(v) feval(nm, v), vals);
    printf("%-10s %s\n", nm, sprintf('%d', r));
  catch err
    printf("%-10s error: %s\n", nm, err.message);
  end
end
try, isscalar(struct('a', 1)), catch err, disp(err.message); end
try, isscalar({1}), catch err, disp(err.message); end
try, isscalar(@sin), catch err, disp(err.message); end
try, isvector('a'), catch err, disp(err.message); end
try, isvector(struct('a', {1, 2})), catch err, disp(err.message); end
try, isrow(''), catch err, disp(err.message); end
try, isrow({}), catch err, disp(err.message); end
try, iscolumn({1; 2}), catch err, disp(err.message); end
try, ismatrix({}), catch err, disp(err.message); end
try, ismatrix(struct()), catch err, disp(err.message); end
try, issquare({1, 2; 3, 4}), catch err, disp(err.message); end
try, issquare(5), catch err, disp(err.message); end
try, issquare([]), catch err, disp(err.message); end
try, isscalar(), catch err, disp(err.message); end
try, isscalar(1, 2), catch err, disp(err.message); end
try, isdiag(eye(2)), catch err, disp(err.message); end
try, isdiag([1 2; 0 3]), catch err, disp(err.message); end
try, istriu([1 2; 0 3]), catch err, disp(err.message); end
try, istril([1 2; 0 3]), catch err, disp(err.message); end
try, issymmetric([1 2; 2 1]), catch err, disp(err.message); end
try, issymmetric([1 2; 3 1]), catch err, disp(err.message); end
try, isnull_free = isempty(zeros(0, 3)), catch err, disp(err.message); end
try, ndims(ones(1, 1, 3)), catch err, disp(err.message); end
try, isvector(ones(1, 1, 3)), catch err, disp(err.message); end
try, isvector(zeros(1, 0)), catch err, disp(err.message); end
try, isscalar(zeros(1, 1, 1)), catch err, disp(err.message); end
printf("done\n");
