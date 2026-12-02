% wrong-type arguments to cell and struct built-ins
try, struct('a'), catch err, disp(err.message); disp(err.identifier); end
try, struct('a', 1, 'b'), catch err, disp(err.message); end
try, struct(5, 1), catch err, disp(err.message); end
try, struct('a', {1, 2}, 'b', {1, 2, 3}), catch err, disp(err.message); end
try, struct('1bad', 1), catch err, disp(err.message); end
try, fieldnames(5), catch err, disp(err.message); end
try, fieldnames({1}), catch err, disp(err.message); end
try, isfield(), catch err, disp(err.message); end
try, rmfield(5, 'a'), catch err, disp(err.message); end
try, setfield(5, 'a', 1), catch err, disp(err.message); end
try, getfield(5, 'a'), catch err, disp(err.message); end
try, cell2mat({1, 'a'}), catch err, disp(err.message); disp(err.identifier); end
try, cell2mat(5), catch err, disp(err.message); end
try, cell2mat({[1 2], [3; 4]}), catch err, disp(err.message); end
try, cell2mat({{1}}), catch err, disp(err.message); end
try, cell(-1), catch err, disp(err.message); end
try, cell('a'), catch err, disp(err.message); end
try, cell({1}), catch err, disp(err.message); end
try, num2cell(), catch err, disp(err.message); end
try, struct2cell(5), catch err, disp(err.message); end
try, cell2struct({1, 2}, {'a'}, 2), catch err, disp(err.message); end
try, cell2struct({1, 2}, {'a', 'b', 'c'}, 2), catch err, disp(err.message); end
try, cellfun(@numel, 5), catch err, disp(err.message); end
try, iscellstr(), catch err, disp(err.message); end
try, orderfields(5), catch err, disp(err.message); end
try, numfields(5), catch err, disp(err.message); end
try, isrow(), catch err, disp(err.message); end
try, cellfun(@(x) x, {1, 2}, 'UniformOutput'), catch err, disp(err.message); end
printf("done\n");
