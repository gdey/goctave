% character class predicates
s = 'aZ 5_!.';
a = isspace(s)
b = isalpha(s)
c = isletter(s)
d = isdigit(s)
f = isupper(s)
g = islower(s)
h = isalnum(s)
k = ispunct(s)
try, m = isxdigit('0aFg'), catch err, disp(err.message); end
try, n = iscntrl(["a\n" char(127)]), catch err, disp(err.message); end
try, p = isgraph('a b'), catch err, disp(err.message); end
try, q = isprint('a b'), catch err, disp(err.message); end
try, r = isascii('a'), catch err, disp(err.message); end
try, t = isspace("a\tb\nc"), catch err, disp(err.message); end
try, u = isalpha(''), catch err, disp(err.message); end
try, v = isalpha(65), catch err, disp(err.message); end
try, w = isdigit(5), catch err, disp(err.message); end
try, x = isdigit('5'), catch err, disp(err.message); end
try, y = isspace({' ', 'a'}), catch err, disp(err.message); end
try, z = isalpha({'a1', 'b'}), catch err, disp(err.message); end
try, isupper(['Ab'; 'cD']), catch err, disp(err.message); end
try, isspace(' '), catch err, disp(err.message); end
try, class(isspace(' ')), catch err, disp(err.message); end
try, isalpha(['a' char(200)]), catch err, disp(err.message); end
try, isdigit(['1' char(178)]), catch err, disp(err.message); end
try, islower('ABC' + 32), catch err, disp(err.message); end
try, isupper(char('abc' - 32)), catch err, disp(err.message); end
try, isalnum('_'), catch err, disp(err.message); end
try, ispunct('_'), catch err, disp(err.message); end
try, ispunct(' '), catch err, disp(err.message); end
try, isspace(char([9 10 11 12 13 32])), catch err, disp(err.message); end
try, isspace(char(0)), catch err, disp(err.message); end
try, isspace(char(160)), catch err, disp(err.message); end
try, isalpha(true), catch err, disp(err.message); end
try, isdigit({}), catch err, disp(err.message); end
printf("done\n");
