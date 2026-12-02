% cellfun/arrayfun ErrorHandler: struct fields and results
1;
function varargout = ce_handler(s, varargin)
  printf("handler: [%s] [%s] index=%d nargs=%d\n", s.message, s.identifier, s.index, numel(varargin));
  varargout{1} = -1;
end
function r = ce_fail(x)
  if x == 2
    error('Ce:two', 'two is bad');
  end
  r = x * 10;
end
try, r1 = cellfun(@ce_fail, {1, 2, 3}, 'ErrorHandler', @ce_handler), catch err, disp(err.message); end
try, r2 = arrayfun(@ce_fail, [1 2 3], 'ErrorHandler', @ce_handler), catch err, disp(err.message); end
try, r3 = cellfun(@ce_fail, {1, 2, 3}, 'ErrorHandler', @(s, varargin) NaN), catch err, disp(err.message); end
try, r4 = cellfun(@ce_fail, {2, 2}, 'ErrorHandler', @(s, varargin) s.index), catch err, disp(err.message); end
try, r5 = cellfun(@ce_fail, {1, 2}, 'ErrorHandler', @(s, varargin) ['x' 'y'], 'UniformOutput', false), catch err, disp(err.message); end
try, r6 = cellfun(@ce_fail, {1, 2}), catch err, disp(['[' err.message '] [' err.identifier ']']); end
try, r7 = cellfun(@(x) x(5), {1, 2}, 'ErrorHandler', @(s, varargin) s.message, 'UniformOutput', false), catch err, disp(err.message); end
try, r8 = cellfun(@(x) x(5), {[1 2]}, 'ErrorHandler', @(s, varargin) s.identifier, 'UniformOutput', false), catch err, disp(err.message); end
try, r9 = cellfun(@ce_fail, {2}, 'ErrorHandler', @(s, varargin) fieldnames(s), 'UniformOutput', false); r9{1}, catch err, disp(err.message); end
try, r10 = cellfun(@ce_fail, {2}, 'ErrorHandler', @(s, x) x + 100), catch err, disp(err.message); end
printf("done\n");
