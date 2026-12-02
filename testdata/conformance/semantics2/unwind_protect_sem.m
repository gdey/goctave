% unwind_protect with errors and with return inside functions
1;
function r = up_ret()
  r = 1;
  unwind_protect
    r = 2;
    return;
  unwind_protect_cleanup
    disp('cleanup after return');
  end_unwind_protect
  r = 3;
end
function up_err()
  unwind_protect
    disp('body');
    error('Up:err', 'boom');
  unwind_protect_cleanup
    disp('cleanup after error');
  end_unwind_protect
  disp('not reached');
end
function r = up_nested()
  r = '';
  unwind_protect
    unwind_protect
      r = [r 'a'];
    unwind_protect_cleanup
      r = [r 'b'];
    end_unwind_protect
    r = [r 'c'];
  unwind_protect_cleanup
    r = [r 'd'];
  end_unwind_protect
end
x = up_ret()
try
  up_err();
catch err
  disp(['[' err.message '] [' err.identifier ']']);
end
y = up_nested()
unwind_protect
  disp('plain body');
unwind_protect_cleanup
  disp('plain cleanup');
end_unwind_protect
try
  unwind_protect
    error('first');
  unwind_protect_cleanup
    disp('cleanup runs before catch');
  end_unwind_protect
catch err
  disp(err.message);
end
try
  unwind_protect
    error('body error');
  unwind_protect_cleanup
    error('cleanup error');
  end_unwind_protect
catch err
  disp(err.message);
end
for k = 1:3
  unwind_protect
    if k == 2, break; end
    printf("iter %d\n", k);
  unwind_protect_cleanup
    printf("cleanup %d\n", k);
  end_unwind_protect
end
printf("done\n");
