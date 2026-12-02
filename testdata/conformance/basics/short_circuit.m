1;
% short-circuit operators skip the right operand; element-wise ones do not
function r = t(msg)
  printf("eval %s\n", msg);
  r = true;
end
function r = f(msg)
  printf("eval %s\n", msg);
  r = false;
end
if f("a") && t("b")
  disp("yes");
else
  disp("no");
end
if t("c") || f("d")
  disp("yes");
end
r = f("e") & t("f");
printf("%d\n", r);
r = t("g") | f("h");
printf("%d\n", r);
x = [];
if !isempty(x) && x(1) > 0
  disp("positive");
else
  disp("guarded");
end
r = t("i") && f("j") || t("k");
printf("%d\n", r);
