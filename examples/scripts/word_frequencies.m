% Word-frequency bar chart for a short text
text = ["the quick brown fox jumps over the lazy dog while the other fox " ...
        "watches the dog and the quick cat watches the fox"];
words = strsplit(text, " ");
[uniq, ~, idx] = unique(words);
counts = accumarray(idx(:), 1)';

% Sort by descending frequency and keep the most common words
[counts, order] = sort(counts, 'descend');
uniq = uniq(order);
top = min(6, numel(uniq));

printf("%d words, %d distinct\n", numel(words), numel(uniq));
for k = 1:top
  printf("%-8s %2d %s\n", uniq{k}, counts(k), repmat('#', 1, counts(k)));
end

figure;
bar(1:top, counts(1:top));
set(gca, 'xtick', 1:top, 'xticklabel', uniq(1:top));
title('Most frequent words');
xlabel('word');
ylabel('occurrences');
grid on
