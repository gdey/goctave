% String processing: tokenising, case conversion and formatting.
text = 'The quick brown fox jumps over the lazy dog';
words = strsplit(text, ' ');
lens = cellfun(@numel, words);
[~, order] = sort(lens, 'descend');
longest = words{order(1)};
printf("longest word: %s (%d letters)\n", longest, lens(order(1)));

caps = cellfun(@(w) [upper(w(1)) w(2:end)], words, 'UniformOutput', false);
title_case = strjoin(caps, ' ');
disp(title_case);

quote = 'it''s a "quoted" string';
dq = "tab\there, newline\\n stays, quote \" and ''";
both = [quote, ' / ', dq];
vowels = sum(ismember(lower(text), 'aeiou'));
fprintf('%d vowels in %d characters\n', vowels, length(text));

s = '';
for k = 1:numel(words)
  w = words{k};
  if mod(k, 2) == 0
    s = [s fliplr(w) ' '];
  else
    s = [s w ' '];
  end
end
s = strtrim(s);
padded = sprintf('%-12s|%8.3f|%5d', 'name', pi, 42);
is_pal = @(str) strcmp(str, fliplr(str));
if is_pal('racecar') && !is_pal("octave")
  disp('palindrome check ok');
end
n = str2double('3.25') + str2num('[1 2 3]')(2);
r = regexprep(text, '(\w+) (\w+)', '$2 $1');
c = num2str(1e6) ; d = mat2str([1 2;3 4]);
