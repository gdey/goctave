% day of week via Zeller, leap years, and a printed calendar month
1;
function tf = is_leap(y)
  tf = (mod(y, 4) == 0 & mod(y, 100) != 0) | mod(y, 400) == 0;
end
function d = days_in_month(y, m)
  table = [31 28 31 30 31 30 31 31 30 31 30 31];
  d = table(m) + (m == 2 && is_leap(y));
end
function w = zeller(y, m, d)
  if m < 3
    m += 12;
    y -= 1;
  end
  K = mod(y, 100);
  J = floor(y / 100);
  h = mod(d + floor(13 * (m + 1) / 5) + K + floor(K / 4) + floor(J / 4) + 5 * J, 7);
  w = mod(h + 6, 7) + 1;
end
function print_month(y, m)
  names = {'January', 'February', 'March', 'April', 'May', 'June', 'July', ...
           'August', 'September', 'October', 'November', 'December'};
  printf("   %s %d\n", names{m}, y);
  printf("Su Mo Tu We Th Fr Sa\n");
  first = zeller(y, m, 1);
  line = repmat(' ', 1, 3 * (first - 1));
  for d = 1:days_in_month(y, m)
    line = [line sprintf('%2d ', d)];
    if mod(first - 1 + d, 7) == 0
      printf("%s\n", deblank(line));
      line = '';
    end
  end
  if !isempty(line)
    printf("%s\n", deblank(line));
  end
end
leap = is_leap([1900 2000 2023 2024 2100])
daynames = {'Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'};
dates = [2000 1 1; 2024 2 29; 1969 7 20; 2026 12 25; 1900 1 1];
for k = 1:rows(dates)
  w = zeller(dates(k, 1), dates(k, 2), dates(k, 3));
  printf("%04d-%02d-%02d is a %s\n", dates(k, :), daynames{w});
end
print_month(2024, 2);
print_month(2023, 10);
feb = arrayfun(@(y) days_in_month(y, 2), 2020:2025)
year_len = arrayfun(@(y) sum(arrayfun(@(m) days_in_month(y, m), 1:12)), [2023 2024])
doy = sum(arrayfun(@(m) days_in_month(2024, m), 1:2)) + 15
fridays_13 = [];
for m = 1:12
  if zeller(2026, m, 13) == 6
    fridays_13(end+1) = m;
  end
end
fridays_13
days_between = 0;
for y = 2000:2023
  days_between += 365 + is_leap(y);
end
days_between
weeks = floor(days_between / 7)
leftover = mod(days_between, 7)
printf("done\n");
