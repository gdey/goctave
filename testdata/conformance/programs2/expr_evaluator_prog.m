% tiny expression tokenizer and recursive-descent evaluator
1;
function toks = tokenize(str)
  toks = {};
  k = 1;
  while k <= numel(str)
    ch = str(k);
    if ch == ' '
      k++;
    elseif any(ch == '0123456789.')
      j = k;
      while j <= numel(str) && any(str(j) == '0123456789.')
        j++;
      end
      toks{end+1} = str2double(str(k:j-1));
      k = j;
    elseif any(ch == '+-*/^()')
      toks{end+1} = ch;
      k++;
    else
      error('Expr:badchar', 'unexpected character %s', ch);
    end
  end
end
function [v, pos] = parse_expr(toks, pos)
  [v, pos] = parse_term(toks, pos);
  while pos <= numel(toks) && ischar(toks{pos}) && any(toks{pos} == '+-')
    op = toks{pos};
    [r, pos] = parse_term(toks, pos + 1);
    if op == '+', v = v + r; else, v = v - r; end
  end
end
function [v, pos] = parse_term(toks, pos)
  [v, pos] = parse_factor(toks, pos);
  while pos <= numel(toks) && ischar(toks{pos}) && any(toks{pos} == '*/')
    op = toks{pos};
    [r, pos] = parse_factor(toks, pos + 1);
    if op == '*', v = v * r; else, v = v / r; end
  end
end
function [v, pos] = parse_factor(toks, pos)
  [v, pos] = parse_unary(toks, pos);
  if pos <= numel(toks) && ischar(toks{pos}) && toks{pos} == '^'
    [r, pos] = parse_factor(toks, pos + 1);
    v = v ^ r;
  end
end
function [v, pos] = parse_unary(toks, pos)
  if pos > numel(toks)
    error('Expr:eof', 'unexpected end of input');
  end
  t = toks{pos};
  if ischar(t) && t == '-'
    [v, pos] = parse_unary(toks, pos + 1);
    v = -v;
  elseif ischar(t) && t == '('
    [v, pos] = parse_expr(toks, pos + 1);
    if pos > numel(toks) || !ischar(toks{pos}) || toks{pos} != ')'
      error('Expr:paren', 'missing closing parenthesis');
    end
    pos++;
  elseif isnumeric(t)
    v = t;
    pos++;
  else
    error('Expr:unexpected', 'unexpected token %s', t);
  end
end
function v = calc(str)
  toks = tokenize(str);
  [v, pos] = parse_expr(toks, 1);
  if pos <= numel(toks)
    error('Expr:trailing', 'trailing input at token %d', pos);
  end
end
toks = tokenize('3 + 4.5*(2 - 1)')
exprs = {'1 + 2 * 3', '(1 + 2) * 3', '2 ^ 3 ^ 2', '-2 ^ 2', '10 / 4 - 1', '2 * (3 + 4) * 5', '-(1 + 1)', '1 - 2 - 3', '8 / 2 / 2', '1.5 + .5'};
for k = 1:numel(exprs)
  printf("%-18s = %g\n", exprs{k}, calc(exprs{k}));
end
bad = {'1 +', '(1 + 2', '1 2', '3 $ 4', ')', ' '};
for k = 1:numel(bad)
  try
    v = calc(bad{k});
    printf("[%s] = %g\n", bad{k}, v);
  catch err
    printf("[%s] -> %s: %s\n", bad{k}, err.identifier, err.message);
  end
end
v = calc('((((7))))')
agree = calc('2*3+4*5') == 2*3+4*5
ntoks = cellfun(@(e) numel(tokenize(e)), exprs)
printf("done\n");
