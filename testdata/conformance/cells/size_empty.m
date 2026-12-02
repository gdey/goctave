% sizes of cell arrays
printf("%d %d\n", size(cell(0, 3)));
printf("%d %d\n", size(cell(3)));
printf("%d %d\n", isempty({}), isempty({[]}));
c = {1, 2, 3; 4, 5, 6};
printf("%d %d %d %d\n", numel(c), length(c), rows(c), columns(c));
printf("%d\n", ndims(c));
printf("%d %d\n", size(c(:)));
printf("%d %d\n", size(c'));
r = reshape(c, 3, 2);
printf("%d %d %d\n", size(r), r{3, 1});
printf("%d\n", c{2, 3});
printf("%d\n", c{end});
printf("%d\n", numel(c(1, :)));
t = c';
printf("%d\n", t{3, 1});
printf("%d\n", isempty(cell(1, 0)));
printf("%d\n", numel(cell(1, 5)));
