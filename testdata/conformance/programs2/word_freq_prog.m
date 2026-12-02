% word frequency with parallel cell/count arrays and sorting
text = 'the quick brown fox jumps over the lazy dog the fox barks and the dog runs';
words = strsplit(text, ' ');
uniq = {};
counts = [];
for k = 1:numel(words)
  w = words{k};
  idx = find(strcmp(uniq, w));
  if isempty(idx)
    uniq{end+1} = w;
    counts(end+1) = 1;
  else
    counts(idx) += 1;
  end
end
nwords = numel(words)
nuniq = numel(uniq)
[sorted_counts, order] = sort(counts, 'descend');
for k = 1:5
  printf("%-6s %d\n", uniq{order(k)}, sorted_counts(k));
end
[u2, ~, j] = unique(words);
counts2 = accumarray(j(:), 1)';
for k = 1:numel(u2)
  printf("%s:%d ", u2{k}, counts2(k));
end
printf("\n");
lens = cellfun(@numel, words);
longest = words{find(lens == max(lens), 1)}
avg_len = mean(lens);
printf("average length %.3f\n", avg_len);
hist_len = accumarray(lens(:), 1)'
starts_with_t = words(cellfun(@(w) w(1) == 't', words))
caps = cellfun(@(w) [upper(w(1)) w(2:end)], words(1:4), 'UniformOutput', false)
joined = strjoin(caps, ' ')
freq = struct();
for k = 1:numel(uniq)
  freq.(uniq{k}) = counts(k);
end
freq.the
names = fieldnames(freq);
numel(names)
once = names(structfun(@(c) c == 1, freq))'
letters = text(text != ' ');
[lc, ~, lj] = unique(letters);
lcount = accumarray(lj(:), 1)';
[~, top] = max(lcount);
printf("most common letter: %s (%d)\n", lc(top), lcount(top));
printf("done\n");
