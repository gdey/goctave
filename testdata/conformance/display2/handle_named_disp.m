% handles to named functions
f = @sin
g = @plus
h = @numel
k = {@cos, @max}
s.f = @abs
m = @isempty
class(f)
disp(f)
func2str(f)
printf("done\n");
