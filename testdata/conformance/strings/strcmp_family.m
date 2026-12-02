% string comparison functions
printf("%d %d\n", strcmp('abc', 'abc'), strcmp('abc', 'ABC'));
printf("%d\n", strcmpi('abc', 'ABC'));
printf("%d %d\n", strncmp('hello', 'help', 3), strncmp('hello', 'help', 4));
printf("%d\n", strncmpi('HELlo', 'help', 3));
disp(strcmp({'a', 'b', 'a'}, 'a'));
disp(strcmp({'a', 'b'}, {'a', 'c'}));
printf("%d\n", strcmp('a', 5));
printf("%d\n", strcmp('abc', 'abcd'));
printf("%d\n", strcmp('', ''));
printf("%d\n", strcmp('a', {'a'}));
printf("%d\n", isequal('a', 'a'));
printf("%d\n", strcmp(97, 'a'));
disp(strncmp({'abc', 'abd', 'xbc'}, 'ab', 2));
printf("%d\n", strcmp("a ", "a"));
printf("%d\n", all('abc' == 'abc'));
try
  r = 'abc' == 'ab';
catch err
  disp(err.message);
end
disp(class(strcmp('a', 'a')));
printf("%d\n", strcmp('abc', "abc"));
