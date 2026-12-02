% strrep, strtrim, deblank
disp(strrep('hello world', 'o', '0'));
disp(strrep('aaa', 'a', 'bb'));
disp(strrep('abc', 'x', 'y'));
disp(strrep('abcabc', 'bc', ''));
printf("[%s]\n", strtrim('  ab  '));
printf("[%s]\n", strtrim("\t x y \n"));
c = strtrim({' a ', 'b  '});
printf("[%s][%s]\n", c{:});
printf("%d\n", length(deblank('ab   ')));
printf("[%s]\n", deblank('  ab  '));
c = strrep({'aa', 'ba'}, 'a', 'x');
printf("%s %s\n", c{:});
disp(strrep('a.b.c', '.', ''));
printf("%d\n", isempty(strtrim('')));
disp(strrep('hello', 'l', 'L'));
disp(strrep("path/to/file", "/", "\\"));
printf("[%s]\n", strtrim('nochange'));
printf("%d\n", length(strtrim(blanks(5))));
