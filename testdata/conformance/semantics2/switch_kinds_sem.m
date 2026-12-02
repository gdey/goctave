% switch on strings, numbers, cells and mixed case lists
1;
function r = sw_classify(x)
  switch x
    case 1
      r = 'one';
    case {2, 3}
      r = 'two-or-three';
    case 'abc'
      r = 'string abc';
    case {'x', 'y', 5}
      r = 'x y or 5';
    case {}
      r = 'empty cell case';
    case []
      r = 'empty matrix case';
    otherwise
      r = 'other';
  end
end
vals = {1, 2, 3, 'abc', 'x', 5, 'ABC', 4, '', [], 'ab', 1.0, true, int8(2), single(3), '1', "abc", 'y'};
for k = 1:numel(vals)
  try
    printf("%d: %s\n", k, sw_classify(vals{k}));
  catch err
    printf("%d: error %s\n", k, err.message);
  end
end
x = 3;
switch x
  case 1, disp('one');
  case 3, disp('three');
  case 3, disp('three again');
end
switch 'a'
  case {'a', 'b'}
    disp('in list');
end
try, eval("switch 7\n otherwise\n disp('only otherwise');\n end"), catch err, disp(err.message); end
try, eval("switch 7\n end"); disp('empty switch ok'); catch err, disp(err.message); end
switch 'abc'
  case 'ABC'
    disp('case-insensitive?');
  case 'abc '
    disp('trailing space?');
  otherwise
    disp('exact match required');
end
y = 2;
switch y
  case x - 1
    disp('expression case');
end
switch [1 2 3]
  case [1 2 3]
    disp('array equal');
  otherwise
    disp('array not matched');
end
switch 1
  case true
    disp('true matches 1');
  otherwise
    disp('true does not match 1');
end
switch 'a'
  case 97
    disp('97 matches a');
  otherwise
    disp('97 does not match a');
end
printf("done\n");
