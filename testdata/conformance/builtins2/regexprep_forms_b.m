% regexprep: backrefs, options, special characters, empty matches
try, a = regexprep('hello world', 'o', '0'), catch err, disp(err.message); end
try, b = regexprep('hello world', '(\w+) (\w+)', '$2 $1'), catch err, disp(err.message); end
try, c = regexprep('abc', '(a)', '[$1]'), catch err, disp(err.message); end
try, d = regexprep('abc', 'B', 'x'), catch err, disp(err.message); end
try, f = regexprep('abc', 'B', 'x', 'ignorecase'), catch err, disp(err.message); end
try, g = regexprep('aaa', 'a', 'b', 'once'), catch err, disp(err.message); end
try, h = regexprep('abc', '', '-'), catch err, disp(err.message); end
try, k = regexprep('abc', 'x*', '-'), catch err, disp(err.message); end
try, m = regexprep('abc', '.', '$0$0'), catch err, disp(err.message); end
try, n = regexprep('abc', '(.)', '$1$1'), catch err, disp(err.message); end
try, p = regexprep('a.b', '.', 'x'), catch err, disp(err.message); end
try, q = regexprep('a.b', '\.', 'x'), catch err, disp(err.message); end
try, r = regexprep('abc', 'b', '\n'), catch err, disp(err.message); end
try, s = double(regexprep('abc', 'b', '\n')), catch err, disp(err.message); end
try, t = regexprep('abc', 'b', '\\'), catch err, disp(err.message); end
try, u = regexprep('abc', 'b', '$'), catch err, disp(err.message); end
try, v = regexprep('abc', 'b', '\$1'), catch err, disp(err.message); end
try, w = regexprep('abc', 'b', '$2'), catch err, disp(err.message); end
try, x = regexprep({'ab', 'cb'}, 'b', 'X'), catch err, disp(err.message); end
try, y = regexprep('abc', {'a', 'b'}, {'1', '2'}), catch err, disp(err.message); end
try, z = regexprep('abc', {'a', 'b'}, 'X'), catch err, disp(err.message); end
try, regexprep('', 'a', 'b'), catch err, disp(err.message); end
try, size(regexprep('', 'a', 'b')), catch err, disp(err.message); end
try, regexprep('abc', 'a|c', ''), catch err, disp(err.message); end
try, regexprep('  trim  ', '^\s+|\s+$', ''), catch err, disp(err.message); end
try, regexprep('a  b   c', '\s+', ' '), catch err, disp(err.message); end
try, regexprep('camelCaseName', '([A-Z])', '_$1'), catch err, disp(err.message); end
try, regexprep('abc', '(?<x>b)', '<$1>'), catch err, disp(err.message); end
try, regexprep('hello', '^(.)', '${upper($1)}'), catch err, disp(err.message); end
try, regexprep('abc', 'b', 'x', 'once', 'ignorecase'), catch err, disp(err.message); end
try, regexprep('abc', 'b'), catch err, disp(err.message); end
try, regexprep('abc', 'b', 5), catch err, disp(err.message); end
try, regexprep(5, 'b', 'x'), catch err, disp(err.message); end
try, regexprep('aBc', '[a-z]', 'x'), catch err, disp(err.message); end
try, regexprep("a\nb", '\n', '+'), catch err, disp(err.message); end
try, regexprep('a\nb', '\\n', '+'), catch err, disp(err.message); end
try, regexprep('abc', '(', 'x'), catch err, disp(err.message); end
try, regexprep('abcabc', 'b', 'X', 'once'), catch err, disp(err.message); end
try, regexprep('abc', 'b', '$0$0$0'), catch err, disp(err.message); end
try, regexprep('abc', '(b)', '$10'), catch err, disp(err.message); end
printf("done\n");
