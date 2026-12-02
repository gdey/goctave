% globals shared between functions; persistent initialisation
1;
function gp_set(v)
  global gp_shared
  gp_shared = v;
end
function r = gp_get()
  global gp_shared
  r = gp_shared;
end
function r = gp_nolink()
  r = exist('gp_shared', 'var');
end
function r = gp_count()
  persistent n
  if isempty(n)
    n = 0;
  end
  n++;
  r = n;
end
r0 = gp_get()
gp_set(5);
r1 = gp_get()
r2 = gp_nolink()
r3 = exist('gp_shared', 'var')
global gp_shared
r4 = gp_shared
gp_shared = 7;
r5 = gp_get()
try, eval('global gp_other = 3'), catch err, disp(err.message); end
try, global gp_other, catch err, disp(err.message); end
try, r6 = gp_other, catch err, disp(err.message); end
global gp_a gp_b
r7 = isempty(gp_a)
r8 = class(gp_a)
c1 = gp_count()
c2 = gp_count()
c3 = gp_count()
try, eval('function r = gp_init_form(), persistent k = 10; k++; r = k; end'); k1 = gp_init_form(), k2 = gp_init_form(), catch err, disp(err.message); end
r9 = isglobal('gp_shared')
r10 = isglobal('c1')
clear gp_shared
r11 = exist('gp_shared', 'var')
r12 = gp_get()
try, clear -global gp_shared, catch err, disp(err.message); end
try, r13 = gp_get(), catch err, disp(err.message); end
x = 1;
global x_not_global_before
r14 = x
printf("done\n");
