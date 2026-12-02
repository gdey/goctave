% text form of anonymous functions
f = @(x) x.^2+1;
disp(func2str(f));
g = @(x, y) x + y;
disp(func2str(g));
k = @() 42;
disp(func2str(k));
h = @(s) [s, "!"];
disp(class(func2str(h)));
p = @(x) sin(x) * 2;
disp(func2str(p));
