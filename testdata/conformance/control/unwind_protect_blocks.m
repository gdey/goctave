1;
% unwind_protect always runs the cleanup block
unwind_protect
  disp("body 1");
unwind_protect_cleanup
  disp("cleanup 1");
end_unwind_protect
try
  unwind_protect
    disp("body 2");
    error("boom");
    disp("not reached");
  unwind_protect_cleanup
    disp("cleanup 2");
  end_unwind_protect
catch err
  printf("caught: %s\n", err.message);
end
function r = guarded()
  r = 1;
  unwind_protect
    r = 2;
    return;
  unwind_protect_cleanup
    disp("cleanup in function");
  end_unwind_protect
end
printf("%d\n", guarded());
for k = 1:3
  unwind_protect
    if k == 2
      break;
    end
    printf("k=%d\n", k);
  unwind_protect_cleanup
    printf("cleanup k=%d\n", k);
  end_unwind_protect
end
