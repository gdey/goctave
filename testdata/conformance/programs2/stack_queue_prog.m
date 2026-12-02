% stack and queue built on cell arrays
1;
function s = stack_push(s, v)
  s{end+1} = v;
end
function [s, v] = stack_pop(s)
  if isempty(s)
    error('Stack:empty', 'pop from empty stack');
  end
  v = s{end};
  s(end) = [];
end
function q = queue_put(q, v)
  q{end+1} = v;
end
function [q, v] = queue_get(q)
  v = q{1};
  q(1) = [];
end
s = {};
s = stack_push(s, 1);
s = stack_push(s, 'two');
s = stack_push(s, [3 3 3]);
depth = numel(s)
[s, top] = stack_pop(s)
[s, top] = stack_pop(s);
top
[s, top] = stack_pop(s);
isempty(s)
try
  [s, top] = stack_pop(s);
catch err
  printf("%s / %s\n", err.identifier, err.message);
end
q = {};
for k = 1:4
  q = queue_put(q, k * k);
end
q
order = [];
while !isempty(q)
  [q, v] = queue_get(q);
  order(end+1) = v;
end
order
size(q)
expr = '3 4 + 2 * 7 -';
toks = strsplit(expr, ' ');
st = {};
for k = 1:numel(toks)
  t = toks{k};
  if any(strcmp(t, {'+', '-', '*', '/'}))
    [st, b] = stack_pop(st);
    [st, a] = stack_pop(st);
    switch t
      case '+', r = a + b;
      case '-', r = a - b;
      case '*', r = a * b;
      case '/', r = a / b;
    end
    st = stack_push(st, r);
  else
    st = stack_push(st, str2double(t));
  end
end
result = st{1}
brackets = '{[()]}([)]';
balanced = true;
bs = {};
for ch = brackets(1:6)
  if any(ch == '([{')
    bs = stack_push(bs, ch);
  else
    [bs, opener] = stack_pop(bs);
    balanced = balanced && any(strcmp([opener ch], {'()', '[]', '{}'}));
  end
end
balanced
ring = zeros(1, 3); head = 0; count = 0;
for v = 1:5
  head = mod(head, 3) + 1;
  ring(head) = v;
  count = min(count + 1, 3);
end
ring, head, count
printf("done\n");
