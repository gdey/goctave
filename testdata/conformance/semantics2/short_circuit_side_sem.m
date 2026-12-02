% && and || short-circuit: which side-effect functions run
1;
function r = sc_t(tag)
  printf("[t:%s]", tag);
  r = true;
end
function r = sc_f(tag)
  printf("[f:%s]", tag);
  r = false;
end
r1 = sc_t('a') && sc_f('b')
r2 = sc_f('a') && sc_t('b')
r3 = sc_t('a') || sc_f('b')
r4 = sc_f('a') || sc_t('b')
r5 = sc_f('a') && sc_f('b') || sc_t('c')
r6 = sc_t('a') || sc_t('b') && sc_f('c')
r7 = sc_t('a') & sc_f('b')
r8 = sc_f('a') & sc_t('b')
r9 = sc_t('a') | sc_f('b')
r10 = sc_f('a') | sc_t('b')
r11 = !sc_t('a') && sc_t('b')
r12 = (sc_f('a') || sc_t('b')) && sc_t('c')
x = [];
r13 = isempty(x) || x(1) > 0
r14 = !isempty(x) && x(1) > 0
try, r15 = [1 1] && 1, catch err, disp(err.message); end
try, r16 = [1 0] || 0, catch err, disp(err.message); end
try, r17 = [] || 1, catch err, disp(err.message); end
try, r18 = [] && 1, catch err, disp(err.message); end
try, r19 = 'a' && 1, catch err, disp(err.message); end
try, r20 = 2 && 3, catch err, disp(err.message); end
try, class(2 && 3), catch err, disp(err.message); end
printf("done\n");
