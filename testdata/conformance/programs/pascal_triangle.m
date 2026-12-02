% Pascal's triangle, centred
n = 6;
row = 1;
width = 3 * n;
for k = 1:n
  line = strtrim(sprintf("%d ", row));
  pad = floor((width - length(line)) / 2);
  printf("%s%s\n", blanks(pad), line);
  row = [row 0] + [0 row];
end
T = zeros(n);
for r = 1:n
  for c = 1:r
    if c == 1 || c == r
      T(r, c) = 1;
    else
      T(r, c) = T(r - 1, c - 1) + T(r - 1, c);
    end
  end
end
disp(T);
printf("%d ", sum(T, 2)); printf("\n");
printf("%d\n", T(6, 3) == nchoosek(5, 2));
