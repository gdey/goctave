1;
% bank-account simulation with structs
function acct = make_account(owner, balance)
  acct = struct("owner", owner, "balance", balance, "history", {{}});
end
function acct = deposit(acct, amount)
  if amount <= 0
    error("Bank:badAmount", "deposit must be positive");
  end
  acct.balance += amount;
  acct.history{end + 1} = sprintf("+%d", amount);
end
function acct = withdraw(acct, amount)
  if amount > acct.balance
    error("Bank:insufficient", "insufficient funds: balance %d, requested %d", acct.balance, amount);
  end
  acct.balance -= amount;
  acct.history{end + 1} = sprintf("-%d", amount);
end
a = make_account("alice", 100);
b = make_account("bob", 20);
a = deposit(a, 50);
a = withdraw(a, 30);
try
  b = withdraw(b, 75);
catch err
  printf("%s | %s\n", err.identifier, err.message);
end
try
  b = deposit(b, -5);
catch err
  printf("%s | %s\n", err.identifier, err.message);
end
amount = 40;
a = withdraw(a, amount);
b = deposit(b, amount);
accounts = [a, b];
for k = 1:numel(accounts)
  acc = accounts(k);
  printf("%-6s %4d  [%s]\n", acc.owner, acc.balance, strjoin(acc.history, " "));
end
printf("total %d\n", sum([accounts.balance]));
rate = 0.05;
bal = a.balance;
for year = 1:3
  bal = bal * (1 + rate);
  printf("year %d: %.2f\n", year, bal);
end
