% character class predicates
disp(isspace('a b'));
disp(isdigit('a1b2'));
disp(isalpha('a1B'));
disp(isupper('aBc'));
disp(islower('aBc'));
disp(isalnum('a_1'));
disp(ispunct('a,b!'));
printf("%d\n", any(isspace('abc')));
printf("%d\n", sum(isdigit('abc123')));
s = 'a1b22';
disp(s(isdigit(s)));
s = 'a b c';
disp(s(!isspace(s)));
disp(isletter('a1'));
t = 'Hello, World 42!';
printf("%d %d %d\n", sum(isalpha(t)), sum(isdigit(t)), sum(isspace(t)));
printf("%d\n", all(isdigit('2024')));
