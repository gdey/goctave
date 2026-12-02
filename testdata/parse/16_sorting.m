function sorted = sorting_demo(v)
  % Several textbook sorting algorithms.
  sorted.bubble = bubble_sort(v);
  sorted.insertion = insertion_sort(v);
  sorted.merge = merge_sort(v);
  sorted.quick = quick_sort(v);
  assert(isequal(sorted.bubble, sorted.merge, sorted.quick, sort(v)));
end

function v = bubble_sort(v)
  n = numel(v);
  do
    swapped = false;
    for i = 2:n
      if v(i-1) > v(i)
        v([i-1 i]) = v([i i-1]);
        swapped = true;
      end
    end
    n--;
  until !swapped
end

function v = insertion_sort(v)
  for i = 2:numel(v)
    key = v(i);
    j = i - 1;
    while j >= 1 && v(j) > key
      v(j+1) = v(j);
      j -= 1;
    end
    v(j+1) = key;
  end
end

function v = merge_sort(v)
  n = numel(v);
  if n <= 1, return; end
  mid = floor(n / 2);
  left = merge_sort(v(1:mid));
  right = merge_sort(v(mid+1:end));
  v = zeros(size(v));
  i = 1; j = 1; k = 1;
  while i <= numel(left) && j <= numel(right)
    if left(i) <= right(j)
      v(k) = left(i); i++;
    else
      v(k) = right(j); j++;
    end
    k++;
  end
  v(k:end) = [left(i:end), right(j:end)];
end

function v = quick_sort(v)
  if numel(v) <= 1, return; end
  pivot = v(ceil(end / 2));
  v = [quick_sort(v(v < pivot)), v(v == pivot), quick_sort(v(v > pivot))];
end
