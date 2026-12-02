1;
% bracket matching with a cell-array stack
function [ok, pos] = balanced(s)
  opening = "([{";
  closing = ")]}";
  stack = {};
  ok = true;
  pos = 0;
  for k = 1:length(s)
    ch = s(k);
    if any(ch == opening)
      stack{end + 1} = ch;
    elseif any(ch == closing)
      want = opening(closing == ch);
      if isempty(stack) || stack{end} != want
        ok = false;
        pos = k;
        return;
      end
      stack(end) = [];
    end
  end
  if !isempty(stack)
    ok = false;
    pos = length(s) + 1;
  end
end
tests = {"(a + b) * [c - {d}]", "((x)", "x)", "{[()]}", "{[(])}", ""};
for k = 1:numel(tests)
  [ok, pos] = balanced(tests{k});
  if ok
    printf("%-22s balanced\n", ["'" tests{k} "'"]);
  else
    printf("%-22s error at %d\n", ["'" tests{k} "'"], pos);
  end
end
depth = 0; deepest = 0;
for ch = "((a)(b(c(d))))"
  depth += (ch == "(") - (ch == ")");
  deepest = max(deepest, depth);
end
printf("%d %d\n", deepest, depth);
