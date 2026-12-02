% concatenation functions
disp(cat(1, [1 2], [3 4]));
disp(cat(2, [1 2], [3 4]));
disp(horzcat([1 2], 3, [4 5]));
disp(vertcat([1 2], [3 4], [5 6]));
disp(horzcat('ab', 'cd'));
printf("%d %d %d\n", size(cat(3, [1 2], [3 4])));
a = [1 2];
b = [3 4];
disp([a; b]);
disp([a, b]);
disp([a'; b']');
z = [[], 1, 2];
printf("%d\n", numel(z));
z = [zeros(1, 0), 5];
printf("%d %d\n", size(z));
try
  bad = ['abc'; 'de'];
catch err
  disp(err.message);
end
try
  bad = vertcat([1 2], [3 4 5]);
catch err
  disp("caught");
end
disp(class([1, 'a']));
disp(class([{1}, {2}]));
printf("%d %d\n", size([{1}, {2}; {3}, {4}]));
