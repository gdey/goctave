1;
% the ~ placeholder discards outputs
function [a, b, c] = three()
  a = 1; b = 2; c = 3;
end
[~, i] = max([3 9 2]);
printf("%d\n", i);
[~, ~, c] = three();
printf("%d\n", c);
[a, ~, c] = three();
printf("%d %d\n", a, c);
[~, idx] = sort([30 10 20]);
disp(idx);
[~, cols] = size(zeros(4, 7));
printf("%d\n", cols);
[m, ~] = min([5 1 4]);
printf("%d\n", m);
[~, where] = ismember(3, [5 4 3 2]);
printf("%d\n", where);
