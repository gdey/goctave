% str2func, feval, func2str and handle call errors
try, str2func(5), catch err, disp(err.message); end
try, str2func('@(x'), catch err, disp(strtok(err.message, "\n")); end
try, str2func(''), catch err, disp(err.message); end
try, str2func({'sin'}), catch err, disp(err.message); end
try, feval(5), catch err, disp(err.message); end
try, feval({1}), catch err, disp(err.message); end
try, feval('sin'), catch err, disp(err.message); end
try, feval(), catch err, disp(err.message); end
try, func2str(5), catch err, disp(err.message); end
try, func2str('sin'), catch err, disp(err.message); end
try, func2str(), catch err, disp(err.message); end
f = @(x) x + 1;
try, f('a', 'b'), catch err, disp(err.message); end
try, f{1}, catch err, disp(err.message); end
try, f + 1, catch err, disp(err.message); end
try, [f, f], catch err, disp(err.message); end
try, f(1)(1), catch err, disp(err.message); end
try, numel(f), catch err, disp(err.message); end
try, size(f), catch err, disp(err.message); end
try, isempty(f), catch err, disp(err.message); end
try, f(:), catch err, disp(err.message); end
try, is_function_handle(), catch err, disp(err.message); end
try, nargin('nosuchfn_sf'), catch err, disp(err.message); end
try, nargin(5), catch err, disp(err.message); end
try, cellfun(f), catch err, disp(err.message); end
try, func2str(@nosuchfn_sf2), catch err, disp(err.message); end
printf("done\n");
