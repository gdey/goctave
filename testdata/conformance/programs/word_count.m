% word frequency count with a struct accumulator
text = "the quick brown fox jumps over the lazy dog the fox barks";
words = strsplit(text, " ");
counts = struct();
for k = 1:numel(words)
  w = words{k};
  if isfield(counts, w)
    counts.(w) += 1;
  else
    counts.(w) = 1;
  end
end
keys = sort(fieldnames(counts));
vals = zeros(1, numel(keys));
for k = 1:numel(keys)
  vals(k) = counts.(keys{k});
end
printf("%d words, %d distinct\n", numel(words), numel(keys));
[~, order] = sort(vals, "descend");
for k = order(1:2)
  printf("%-6s %d %s\n", keys{k}, vals(k), repmat("*", 1, vals(k)));
end
longest = "";
for k = 1:numel(keys)
  if length(keys{k}) > length(longest)
    longest = keys{k};
  end
end
printf("longest: %s\n", longest);
lens = cellfun(@length, words);
printf("mean length: %.3f\n", mean(lens));
once = keys(vals == 1);
printf("once: %s\n", strjoin(once(:)', " "));
