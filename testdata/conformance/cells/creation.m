% creating cell arrays
c = {};
printf("%d %d %d\n", size(c), isempty(c));
c = cell(2, 3);
printf("%d %d\n", size(c));
printf("%d\n", all(cellfun(@isempty, c(:))));
printf("%d %d\n", size(cell(2)));
c = {1, 'two', [3 4 5]};
printf("%d %s %s %s\n", numel(c), class(c), class(c{2}), class(c{3}));
c2 = {1, 2; 3, 4};
printf("%d %d\n", size(c2));
printf("%d %d\n", iscell(c), iscell(5));
c3 = {[1 2; 3 4], {5, 6}, @sin, true};
printf("%s ", class(c3{1}), class(c3{2}), class(c3{3}), class(c3{4}));
printf("\n");
c4 = {1, ...
      2};
printf("%d\n", numel(c4));
c5 = {'a'; 'b'; 'c'};
printf("%d %d\n", size(c5));
c6 = {};
c6{2, 2} = 1;
printf("%d %d\n", size(c6));
d = {1, 2, 3}';
printf("%d %d\n", size(d));
e = cell(1, 3);
e{2} = 'mid';
printf("%d %d %d\n", isempty(e{1}), isempty(e{2}), isempty(e{3}));
disp(class(e{1}));
