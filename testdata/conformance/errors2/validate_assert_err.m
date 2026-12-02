% validateattributes and assert failure messages
try, validateattributes(5, {'char'}, {}), catch err, disp(err.message); disp(err.identifier); end
try, validateattributes('a', {'numeric'}, {}), catch err, disp(err.message); end
try, validateattributes(-1, {'numeric'}, {'positive'}), catch err, disp(err.message); disp(err.identifier); end
try, validateattributes(1.5, {'numeric'}, {'integer'}), catch err, disp(err.message); end
try, validateattributes([1 2 3], {'numeric'}, {'scalar'}), catch err, disp(err.message); end
try, validateattributes([1 2 3], {'numeric'}, {'size', [1 2]}), catch err, disp(err.message); end
try, validateattributes(5, {'numeric'}, {'<', 3}), catch err, disp(err.message); end
try, validateattributes(5, {'numeric', 'char'}, {'vector', 'nonempty'}); disp('valid'), catch err, disp(err.message); end
try, validateattributes(5, {'char'}, {}, 'myfunc', 'ARG', 2), catch err, disp(err.message); end
try, assert(false), catch err, disp(err.message); disp(err.identifier); end
try, assert(0), catch err, disp(err.message); end
try, assert([1 1 0]), catch err, disp(err.message); end
try, assert([]), catch err, disp(err.message); end
try, assert(1, 2), catch err, disp(err.message); end
try, assert([1 2 3], [1 2 4]), catch err, disp(err.message); end
try, assert(pi, 3.14, 0.001), catch err, disp(err.message); end
try, assert('abc', 'abd'), catch err, disp(err.message); end
try, assert({1}, {2}), catch err, disp(err.message); end
try, assert(false, 'custom %d', 5), catch err, disp(err.message); end
try, assert(false, 'My:id', 'with id %s', 'x'), catch err, disp(err.message); disp(err.identifier); end
try, assert(1, 1); disp('equal ok'), catch err, disp(err.message); end
try, assert(pi, 3.14159, 1e-3); disp('tol ok'), catch err, disp(err.message); end
try, assert([1 2], [1 2 3]), catch err, disp(err.message); end
try, assert(int8(1), 1), catch err, disp(err.message); end
try, x = 3; assert(x > 5), catch err, disp(err.message); end
printf("done\n");
