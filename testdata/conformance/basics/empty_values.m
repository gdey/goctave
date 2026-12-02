% empty matrices
x = [];
printf("%d\n", isempty(x));
printf("%d %d\n", size(x));
printf("%d %d\n", size(zeros(0, 3)));
printf("%d %d\n", size(ones(2, 0)));
printf("%d\n", numel(zeros(0, 3)));
y = x + 1;
printf("%d\n", isempty(y));
z = [[] 1 2];
printf("%d\n", numel(z));
z = [x, 5; x, 6];
printf("%d %d\n", size(z));
printf("%d\n", isempty(''));
printf("%d\n", isempty(' '));
printf("%d\n", isempty(0));
printf("%d\n", isempty({}));
printf("%d %d\n", size(''));
printf("%d %d\n", size(""));
if []
  disp("empty is true");
else
  disp("empty is false");
end
printf("%d\n", length([]));
printf("%d\n", columns(zeros(0, 3)));
printf("%d\n", rows(zeros(0, 3)));
disp(class([]));
