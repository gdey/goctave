function result = old_style(x)
% Functions without end keywords; the file ends them.
result = helper_one(x) + helper_two(x);
if result > 10
  result = 10;
end

function y = helper_one(x)
y = 0;
for k = 1:numel(x)
  y = y + x(k);
end

function y = helper_two(x)
y = 1;
k = 1;
while k <= numel(x)
  y = y * x(k);
  k = k + 1;
end
