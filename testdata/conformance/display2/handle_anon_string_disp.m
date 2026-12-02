% anonymous functions whose body starts with a single-quoted string
f1 = @(x) 'str'
f2 = @(x) 'it''s'
f3 = @() 'a'
f4 = @(x) ['a' 'b']
f5 = @(x) {'a', "b"}
f3()
f2(1)
class(f1(0))
printf("done\n");
