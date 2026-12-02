% how numeric literals appear in anonymous function text
f1 = @() 1.5
f2 = @() 1e10
f3 = @() 0.1
f4 = @() 1e-5
f5 = @() 100000
f6 = @() 3i
f7 = @() pi
f8 = @() 1/3
f9 = @() 0x1F
f10 = @() true
f11 = @() 1.0
f12 = @() 123456789
f13 = @() .5
f14 = @(x) x(1, :)
f15 = @() Inf
printf("done\n");
