% bank ledger with a struct array; grade book with sorting and tied ranks
ledger = struct('day', {}, 'desc', {}, 'amount', {});
entries = {1, 'salary', 2500; 3, 'rent', -900; 5, 'groceries', -120.5; 9, 'refund', 35.25; 12, 'utilities', -80; 15, 'groceries', -64.75};
for k = 1:rows(entries)
  ledger(end+1) = struct('day', entries{k, 1}, 'desc', entries{k, 2}, 'amount', entries{k, 3});
end
n_entries = numel(ledger)
amounts = [ledger.amount]
balance = cumsum(amounts);
for k = 1:numel(ledger)
  printf("day %2d %-10s %9.2f %9.2f\n", ledger(k).day, ledger(k).desc, ledger(k).amount, balance(k));
end
income = sum(amounts(amounts > 0))
spending = -sum(amounts(amounts < 0))
final_balance = balance(end)
[cats, ~, idx] = unique({ledger.desc});
totals = accumarray(idx(:), amounts(:))';
for k = 1:numel(cats)
  printf("%-10s %9.2f\n", cats{k}, totals(k));
end
[~, biggest] = min(amounts);
largest_expense = ledger(biggest)
lowest_balance_day = ledger(find(balance == min(balance), 1)).day
names = {'ann', 'bob', 'cy', 'dee', 'eve'};
scores = [88 92 75; 95 90 93; 70 65 80; 88 92 75; 60 85 90];
avg = mean(scores, 2)'
[sorted_avg, order] = sort(avg, 'descend');
ranks = zeros(1, numel(avg));
for k = 1:numel(avg)
  ranks(k) = 1 + sum(avg > avg(k));
end
ranks
for k = order
  printf("%-4s %6.2f rank %d\n", names{k}, avg(k), ranks(k));
end
letters = repmat('F', 1, numel(avg));
letters(avg >= 60) = 'D';
letters(avg >= 70) = 'C';
letters(avg >= 80) = 'B';
letters(avg >= 90) = 'A';
letters
best_per_test = max(scores)
[~, who] = max(scores);
top_names = names(who)
above_mean = names(avg > mean(avg))
spread = max(scores(:)) - min(scores(:))
curve = min(scores + 5, 100);
curved_avg = round(mean(curve, 2)' * 100) / 100
tied = names(ranks == ranks(1))
printf("done\n");
