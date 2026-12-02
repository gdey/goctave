% end in invalid or unusual contexts (through eval so parse errors are caught)
x = [1 2 3];
f = @(v) v * 2;
try, eval('f(end)'), catch err, disp(err.message); end
try, eval('y = sin(end)'), catch err, disp(err.message); end
try, eval('y = end;'), catch err, disp(strtok(err.message, "\n")); end
try, eval('y = end + 1;'), catch err, disp(strtok(err.message, "\n")); end
try, eval('y = [1 2 end];'), catch err, disp(strtok(err.message, "\n")); end
try, x(end + 2), catch err, disp(err.message); end
try, x(end, end, end), catch err, disp(err.message); end
try, x(end - 3), catch err, disp(err.message); end
try, x(end / 2), catch err, disp(err.message); end
try, eval('nosuch(end)'), catch err, disp(err.message); end
c = {1, [4 5 6]};
c{end}(end)
x(min(end, 10))
x(end)(end)
try, c{end + 1}, catch err, disp(err.message); end
s.v = [7 8 9];
s.v(end)
try, s(end).v(end + 1), catch err, disp(err.message); end
try, numel(x(end:end + 1)), catch err, disp(err.message); end
printf("done\n");
