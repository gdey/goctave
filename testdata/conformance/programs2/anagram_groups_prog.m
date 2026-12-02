% palindromes and anagram grouping using sorted characters as keys
1;
function tf = is_palindrome(s)
  t = lower(s(isletter(s) | isdigit(s)));
  tf = strcmp(t, fliplr(t));
end
words = {'listen', 'silent', 'enlist', 'google', 'gogole', 'cat', 'act', 'tac', 'dog'};
keys = cellfun(@(w) sort(w), words, 'UniformOutput', false)
[ukeys, ~, grp] = unique(keys);
ngroups = numel(ukeys)
for g = 1:ngroups
  members = words(grp == g);
  printf("%-8s -> %s\n", ukeys{g}, strjoin(members, ', '));
end
sizes = accumarray(grp(:), 1)'
[~, biggest] = max(sizes);
largest_group = sort(words(grp == biggest))
singles = words(sizes(grp) == 1)
phrases = {'A man, a plan, a canal: Panama', 'hello', 'Was it a car or a cat I saw?', 'ab'};
empty_is_palindrome = is_palindrome('')
for k = 1:numel(phrases)
  printf("[%s] %d\n", phrases{k}, is_palindrome(phrases{k}));
end
pal = cellfun(@is_palindrome, phrases)
nums = 100:130;
numpal = nums(arrayfun(@(n) is_palindrome(num2str(n)), nums))
s = 'racecarxyz';
best = '';
for i = 1:numel(s)
  for j = i:numel(s)
    sub = s(i:j);
    if numel(sub) > numel(best) && strcmp(sub, fliplr(sub))
      best = sub;
    end
  end
end
best
are_anagrams = @(a, b) strcmp(sort(lower(a)), sort(lower(b)));
are_anagrams('Dormitory', 'dirtyroom')
are_anagrams('abc', 'abd')
letter_counts = histc(double('mississippi'), double('a'):double('z'));
present = char(find(letter_counts) + 96)
counts = letter_counts(letter_counts > 0)
printf("done\n");
