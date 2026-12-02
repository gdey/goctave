% numel, ndims, length, isempty on many kinds of values
numel([1 2 3; 4 5 6])
numel([])
numel('hello')
numel({1, 2, 3})
numel(struct('a', {1, 2}))
numel(5)
numel(zeros(2, 3, 4))
ndims(5)
ndims(zeros(2, 3, 4))
ndims(zeros(2, 3, 1))
ndims(zeros(2, 3, 1, 1, 2))
ndims([])
ndims({})
length(zeros(3, 7))
length(zeros(7, 3))
length([])
length(zeros(0, 5))
length(zeros(2, 3, 9))
length('abc')
isempty(zeros(0, 5))
isempty(' ')
isempty({[]})
isempty(struct())
isempty(struct('a', {}))
try, numel(@sin), catch err, disp(err.message); end
try, numel(1:0), catch err, disp(err.message); end
try, numel([1 2 3], 1:2), catch err, disp(err.message); end
try, numel([1 2 3; 4 5 6], 1, ':'), catch err, disp(err.message); end
try, numel([1 2 3; 4 5 6], ':', ':'), catch err, disp(err.message); end
try, length(struct('a', {1, 2, 3})), catch err, disp(err.message); end
try, ndims(@sin), catch err, disp(err.message); end
class(numel([1 2]))
printf("done\n");
