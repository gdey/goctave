% warning() called inside functions prints a call trace
1;
function wf_inner()
  warning('Wf:inner', 'from inner %d', 1);
end
function wf_outer()
  disp('before');
  wf_inner();
  disp('after');
end
function r = wf_value(x)
  if x < 0
    warning('negative input');
  end
  r = abs(x);
end
wf_inner();
wf_outer();
r = wf_value(-3)
r = wf_value(3)
f = @() warning('from anonymous');
f();
cellfun(@(v) wf_value(v), {-1, 2})
[msg, id] = lastwarn();
disp(['[' msg '] [' id ']']);
printf("done\n");
