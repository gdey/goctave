% numbers to English words
1;
function s = small_words(n)
  ones_w = {'one', 'two', 'three', 'four', 'five', 'six', 'seven', 'eight', 'nine', 'ten', ...
            'eleven', 'twelve', 'thirteen', 'fourteen', 'fifteen', 'sixteen', 'seventeen', 'eighteen', 'nineteen'};
  tens_w = {'', 'twenty', 'thirty', 'forty', 'fifty', 'sixty', 'seventy', 'eighty', 'ninety'};
  s = '';
  if n >= 100
    s = [ones_w{floor(n / 100)} ' hundred'];
    n = mod(n, 100);
    if n > 0, s = [s ' and ']; end
  end
  if n >= 20
    s = [s tens_w{floor(n / 10)}];
    if mod(n, 10) > 0
      s = [s '-' ones_w{mod(n, 10)}];
    end
  elseif n > 0
    s = [s ones_w{n}];
  end
end
function s = number_words(n)
  if n == 0
    s = 'zero';
    return;
  end
  if n < 0
    s = ['minus ' number_words(-n)];
    return;
  end
  scales = {'', ' thousand', ' million', ' billion'};
  parts = {};
  k = 1;
  while n > 0
    chunk = mod(n, 1000);
    if chunk > 0
      parts = [{[small_words(chunk) scales{k}]}, parts];
    end
    n = floor(n / 1000);
    k++;
  end
  s = strjoin(parts, ', ');
end
tests = [0 7 13 20 21 99 100 101 110 342 1000 1001 12345 1000000 2000019 -45 999999999];
for t = tests
  printf("%d: %s\n", t, number_words(t));
end
w = number_words(88)
len = numel(number_words(373))
lens = arrayfun(@(n) numel(number_words(n)), 1:20)
[~, longest] = max(lens)
first_with_a = find(arrayfun(@(n) any(number_words(n) == 'a'), 1:200), 1)
ordinal = @(n) [num2str(n) {'th', 'st', 'nd', 'rd', 'th'}{min(mod(n, 10), 4) + 1 + 0 * n}];
try, o = arrayfun(@(n) ordinal(n), [1 2 3 4 21 22 23], 'UniformOutput', false), catch err, disp(err.message); end
printf("done\n");
