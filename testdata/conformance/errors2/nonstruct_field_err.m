% field access on values that are not structs
x = 5;
try, x.field, catch err, disp(err.message); disp(err.identifier); end
try, x.field = 1, catch err, disp(err.message); disp(err.identifier); end
c = {1};
try, c.field, catch err, disp(err.message); end
try, c.field = 1, catch err, disp(err.message); end
s = 'str';
try, s.field, catch err, disp(err.message); end
try, s.field = 1, catch err, disp(err.message); end
f = @sin;
try, f.field, catch err, disp(err.message); end
b = true;
try, b.field, catch err, disp(err.message); end
n = int8(1);
try, n.field, catch err, disp(err.message); end
try, eval('[1 2 3].field'), catch err, disp(err.message); end
try, c{1}.field, catch err, disp(err.message); end
t.a = 5;
try, t.a.b, catch err, disp(err.message); end
try, t.a.b = 1, catch err, disp(err.message); end
try, t.(5), catch err, disp(err.message); end
try, t.({1}), catch err, disp(err.message); end
try, t.(5) = 1, catch err, disp(err.message); end
try, t.('') = 1, catch err, disp(err.message); end
try, t.('a b') = 1, catch err, disp(err.message); end
e = [];
try, e.field = 1, catch err, disp(err.message); end
printf("done\n");
