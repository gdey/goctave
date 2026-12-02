% anonymous function text normalisation: operators
f1 = @(x) x+1
f2 = @(x)x.^2
f3 = @(x, y) x*y - x/y
f4 = @(a,b)a&&b||!a
f5 = @(x) -x
f6 = @(x) x'
f7 = @(x) x.'
f8 = @() 42
f9 = @(x) x==1|x~=2
f10 = @(x) (x + 1) * 2
f11 = @(x) x \ 2
f12 = @(x) ~x
f13 = @(x) x + +1
f14 = @(x) 2^-x
f15 = @(x) x <= 3 & x >= 1
printf("done\n");
