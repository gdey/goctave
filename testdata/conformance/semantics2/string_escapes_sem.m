% escape processing in double- versus single-quoted strings
try, double("a\tb"), catch err, disp(err.message); end
try, double('a\tb'), catch err, disp(err.message); end
try, double("a\nb"), catch err, disp(err.message); end
try, double('a\nb'), catch err, disp(err.message); end
try, double("\\"), catch err, disp(err.message); end
try, double('\\'), catch err, disp(err.message); end
try, double("\""), catch err, disp(err.message); end
try, double('"'), catch err, disp(err.message); end
try, double("'"), catch err, disp(err.message); end
try, double(''''), catch err, disp(err.message); end
try, double("\x41"), catch err, disp(err.message); end
try, double("\101"), catch err, disp(err.message); end
try, double("\0"), catch err, disp(err.message); end
try, double("a\0b"), catch err, disp(err.message); end
try, double("\a\b\f\r\v"), catch err, disp(err.message); end
try, double(""), catch err, disp(err.message); end
try, double(''), catch err, disp(err.message); end
try, size(""), catch err, disp(err.message); end
try, size(''), catch err, disp(err.message); end
try, length(""), catch err, disp(err.message); end
try, length("\n"), catch err, disp(err.message); end
try, length('\n'), catch err, disp(err.message); end
x = 'it''s'
y = "say ""hi"""
z = "it's"
w = 'say "hi"'
try, eval('double("\e")'), catch err, disp(err.message); end
try, ["abc" 'def'], catch err, disp(err.message); end
try, ['abc', "\n"](end) == 10, catch err, disp(err.message); end
try, "a" == 'a', catch err, disp(err.message); end
try, isequal("a\\n", 'a\n'), catch err, disp(err.message); end
try, class("a"), catch err, disp(err.message); end
try, class('a'), catch err, disp(err.message); end
try, strcat("a", 'b'), catch err, disp(err.message); end
try, ["a";'b'], catch err, disp(err.message); end
try, regexprep('a\nb', '\\n', '!'), catch err, disp(err.message); end
try, regexprep("a\nb", '\n', '!'), catch err, disp(err.message); end
try, strrep('a\nb', '\n', '!'), catch err, disp(err.message); end
try, strrep("a\nb", '\n', '!'), catch err, disp(err.message); end
try, printf('%s\n', 'single\tquoted'), catch err, disp(err.message); end
try, printf("%s\n", 'single\tquoted'), catch err, disp(err.message); end
try, printf('%s\n', "double\\quoted"), catch err, disp(err.message); end
try, printf('a\\b\n'), catch err, disp(err.message); end
try, printf('q:%%\n'), catch err, disp(err.message); end
try, double(sprintf('\\x41')), catch err, disp(err.message); end
try, double(sprintf('\x41')), catch err, disp(err.message); end
try, eval('double("\q")'), catch err, disp(err.message); end
try, eval('double("\8")'), catch err, disp(err.message); end
printf("done\n");
