% regexprep
disp(regexprep('abc', '(.)', '$1$1'));
disp(regexprep('hello world', '(\w+) (\w+)', '$2 $1'));
disp(regexprep('hello world', 'o', '0', 'once'));
printf("[%s]\n", regexprep('  a  b ', '\s+', ' '));
disp(regexprep('Hello', 'l+', 'L'));
disp(regexprep('abc', '^a', '>'));
disp(regexprep('2024-01-15', '(\d+)-(\d+)-(\d+)', '$3/$2/$1'));
disp(regexprep('abc', 'B', 'x', 'ignorecase'));
disp(regexprep('a1b2', '\d', ''));
disp(regexprep('snake_case_name', '_(\w)', '-$1'));
disp(regexprep('aaa', 'a', 'b', 'once'));
c = regexprep({'ab', 'cb'}, 'b', 'x');
printf("%s %s\n", c{:});
disp(regexprep('x', 'y', 'z'));
disp(regexprep('hello', '[aeiou]', '*'));
disp(regexprep('abc', '(a)(b)(c)', '$3$2$1'));
printf("[%s]\n", regexprep('  trim  ', '^\s+|\s+$', ''));
disp(regexprep('one  two   three', ' +', ' '));
