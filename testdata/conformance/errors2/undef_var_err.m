% undefined variables in several expression contexts
try, y = nosuchvar; catch err, disp(err.message); disp(err.identifier); end
try, y = nosuchvar + 1; catch err, disp(err.message); end
try, y = 1 + nosuchvar; catch err, disp(err.message); end
try, y = [1, nosuchvar]; catch err, disp(err.message); end
try, y = {nosuchvar}; catch err, disp(err.message); end
try, nosuchvar, catch err, disp(err.message); end
try, y = nosuchvar(1); catch err, disp(err.message); end
try, y = nosuchvar.field; catch err, disp(err.message); end
try, y = nosuchvar{1}; catch err, disp(err.message); end
try, y = sin(nosuchvar); catch err, disp(err.message); end
try, nosuchvar(2) += 1; catch err, disp(err.message); end
try, nosuchvar++; catch err, disp(err.message); end
try, y = -nosuchvar; catch err, disp(err.message); end
try, y = nosuchvar'; catch err, disp(err.message); end
try, if nosuchvar, disp(1); end, catch err, disp(err.message); end
try, y = @() nosuchvar; y(), catch err, disp(err.message); end
x = 1;
clear x
try, y = x; catch err, disp(err.message); end
printf("done\n");
