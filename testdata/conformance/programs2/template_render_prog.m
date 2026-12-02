% simple template rendering with regexprep and a lookup struct
1;
function out = render(tpl, vars)
  out = tpl;
  names = fieldnames(vars);
  for k = 1:numel(names)
    val = vars.(names{k});
    if isnumeric(val)
      val = num2str(val);
    end
    out = strrep(out, ['{{' names{k} '}}'], val);
  end
  out = regexprep(out, '\{\{\w+\}\}', '<missing>');
end
vars.name = 'World';
vars.count = 3;
vars.price = 9.5;
r1 = render('Hello, {{name}}!', vars)
r2 = render('{{count}} items at {{price}} each', vars)
r3 = render('{{name}} {{unknown}} {{name}}', vars)
r4 = render('no placeholders', vars)
keys = regexp('a={{x}}, b={{y}}, c={{x}}', '\{\{(\w+)\}\}', 'tokens');
keys = cellfun(@(t) t{1}, keys, 'UniformOutput', false)
uniq_keys = unique(keys)
snake = regexprep('someVariableName', '([a-z])([A-Z])', '$1_$2');
snake = lower(snake)
title_case = regexprep('hello big world', '(^|\s)(\w)', '$1${upper($2)}')
squeezed = regexprep('too    many   spaces', '\s+', ' ')
digits_only = regexprep('tel: (555) 123-4567', '\D', '')
masked = regexprep('card 1234567812345678', '\d{12}(\d{4})', '************$1')
swapped = regexprep('Doe, John', '(\w+), (\w+)', '$2 $1')
rows_txt = {};
items = struct('n', {'apple', 'kiwi'}, 'q', {3, 12});
for k = 1:numel(items)
  rows_txt{end+1} = render('- {{n}}: {{q}}', items(k));
end
printf("%s\n", rows_txt{:});
report = strjoin(rows_txt, ' | ')
width = max(cellfun(@numel, rows_txt))
padded = cellfun(@(s) sprintf('%-*s|', width, s), rows_txt, 'UniformOutput', false)
printf("done\n");
