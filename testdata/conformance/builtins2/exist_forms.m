% exist on variables, functions and missing names
1;
function ex_helper()
end
xv = 5;
try, a = exist('xv'), catch err, disp(err.message); end
try, b = exist('nosuch_thing_zz'), catch err, disp(err.message); end
try, c = exist('sin'), catch err, disp(err.message); end
try, d = exist('strsplit'), catch err, disp(err.message); end
try, f = exist('ex_helper'), catch err, disp(err.message); end
try, g = exist('xv', 'var'), catch err, disp(err.message); end
try, h = exist('xv', 'builtin'), catch err, disp(err.message); end
try, k = exist('sin', 'builtin'), catch err, disp(err.message); end
try, m = exist('sin', 'var'), catch err, disp(err.message); end
try, n = exist('sin', 'file'), catch err, disp(err.message); end
try, p = exist('strsplit', 'file') > 0, catch err, disp(err.message); end
try, q = exist('pi'), catch err, disp(err.message); end
try, r = exist('if'), catch err, disp(err.message); end
try, s = exist(''), catch err, disp(err.message); end
try, t = exist(5), catch err, disp(err.message); end
try, u = exist(), catch err, disp(err.message); end
try, v = exist('xv', 'bogus'), catch err, disp(err.message); end
try, w = exist('ex_helper', 'var'), catch err, disp(err.message); end
clear xv
try, x = exist('xv'), catch err, disp(err.message); end
try, y = isvarname('abc'), catch err, disp(err.message); end
try, z = isvarname('1abc'), catch err, disp(err.message); end
try, isvarname('a_b'), catch err, disp(err.message); end
try, isvarname('_a'), catch err, disp(err.message); end
try, isvarname('a b'), catch err, disp(err.message); end
try, isvarname(''), catch err, disp(err.message); end
try, isvarname('for'), catch err, disp(err.message); end
try, isvarname(5), catch err, disp(err.message); end
try, isvarname('a.b'), catch err, disp(err.message); end
try, iskeyword('for'), catch err, disp(err.message); end
try, iskeyword('sin'), catch err, disp(err.message); end
try, iskeyword('end'), catch err, disp(err.message); end
try, iskeyword('endif'), catch err, disp(err.message); end
try, is_function_handle(@ex_helper), catch err, disp(err.message); end
try, isargout(1), catch err, disp(err.message); end
printf("done\n");
