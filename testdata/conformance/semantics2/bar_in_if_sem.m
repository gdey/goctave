% | and & inside if/while conditions short-circuit; elsewhere they do not
1;
function r = bi_t(tag)
  printf("[t:%s]", tag);
  r = true;
end
function r = bi_f(tag)
  printf("[f:%s]", tag);
  r = false;
end
if bi_t('a') | bi_f('b'), disp(' if-or taken'); end
if bi_f('a') & bi_t('b'), disp(' taken'); else, disp(' if-and not taken'); end
if bi_f('a') | bi_t('b'), disp(' if-or2 taken'); end
if bi_t('a') & bi_t('b'), disp(' if-and2 taken'); end
n = 0;
while bi_f('w') & bi_t('x')
  n++;
end
disp(' while done');
y = bi_t('a') | bi_f('b');
disp(' assignment evaluated both?');
if (bi_t('a') | bi_f('b')), disp(' parenthesised'); end
if bi_t('a') | bi_f('b') | bi_f('c'), disp(' chain'); end
if [1 1] | bi_f('m'), disp(' matrix lhs'); end
if bi_t('a') | [0 0], disp(' matrix rhs'); end
z = 0;
if z | bi_t('q'), disp(' zero lhs'); end
do
  n++;
until bi_t('u') | bi_f('v')
disp(' until done');
k = bi_t('a') || bi_f('b');
disp(' double bar');
printf("done\n");
