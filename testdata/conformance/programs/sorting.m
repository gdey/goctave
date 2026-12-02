1;
% sorting algorithms written by hand
function v = bubble_sort(v)
  n = numel(v);
  do
    swapped = false;
    for k = 1:n - 1
      if v(k) > v(k + 1)
        v([k k + 1]) = v([k + 1 k]);
        swapped = true;
      end
    end
    n--;
  until !swapped
end
function v = quick_sort(v)
  if numel(v) <= 1
    return;
  end
  pivot = v(1);
  rest = v(2:end);
  v = [quick_sort(rest(rest < pivot)), pivot, quick_sort(rest(rest >= pivot))];
end
function v = insertion_sort(v)
  for k = 2:numel(v)
    key = v(k);
    j = k - 1;
    while j >= 1 && v(j) > key
      v(j + 1) = v(j);
      j--;
    end
    v(j + 1) = key;
  end
end
function v = merge_sort(v)
  n = numel(v);
  if n <= 1
    return;
  end
  mid = floor(n / 2);
  a = merge_sort(v(1:mid));
  b = merge_sort(v(mid + 1:end));
  v = zeros(1, n);
  i = 1; j = 1;
  for k = 1:n
    if j > numel(b) || (i <= numel(a) && a(i) <= b(j))
      v(k) = a(i); i++;
    else
      v(k) = b(j); j++;
    end
  end
end
data = [34 7 23 32 5 62 32 7 1];
printf("%d ", bubble_sort(data)); printf("\n");
printf("%d ", quick_sort(data)); printf("\n");
printf("%d ", insertion_sort(data)); printf("\n");
printf("%d ", merge_sort(data)); printf("\n");
printf("%d\n", isequal(bubble_sort(data), sort(data)));
printf("%d\n", isequal(quick_sort([]), []));
printf("%d ", merge_sort([3 -1 2])); printf("\n");
printf("%d ", data); printf("\n");
