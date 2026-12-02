% plain format resets; format with output; switching repeatedly
format long
x = pi
format
x
format long
y = [pi; 1]
format short
y
try, fmt = format, catch err, disp(err.message); end
try, format long; fmt = format, catch err, disp(err.message); end
format short
z = single(pi)
printf("done\n");
