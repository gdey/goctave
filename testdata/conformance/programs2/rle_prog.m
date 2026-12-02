% run-length encoding and decoding
1;
function [vals, lens] = rle_encode(v)
  if isempty(v)
    vals = v; lens = [];
    return;
  end
  ends = [find(v(1:end-1) != v(2:end)), numel(v)];
  vals = v(ends);
  lens = diff([0, ends]);
end
function v = rle_decode(vals, lens)
  v = repelem_by_hand(vals, lens);
end
function out = repelem_by_hand(vals, lens)
  out = vals([]);
  for k = 1:numel(vals)
    out = [out, repmat(vals(k), 1, lens(k))];
  end
end
function s = rle_string(str)
  [c, n] = rle_encode(str);
  s = '';
  for k = 1:numel(c)
    if n(k) == 1
      s = [s c(k)];
    else
      s = [s sprintf('%d%s', n(k), c(k))];
    end
  end
end
[vals, lens] = rle_encode([1 1 1 2 2 3 1 1])
back = rle_decode(vals, lens)
isequal(back, [1 1 1 2 2 3 1 1])
[c, n] = rle_encode('aaabccdddd')
class(c)
packed = rle_string('aaabccdddd')
packed2 = rle_string('abc')
packed3 = rle_string('zzzzzzzzzzzz')
[e1, e2] = rle_encode([])
[s1, s2] = rle_encode(7)
bits = [0 0 0 0 1 1 0 1 1 1 1 1 0];
[bv, bl] = rle_encode(bits);
printf("%d:%d ", [bv; bl]); printf("\n");
longest_run = max(bl(bv == 1))
start_of_longest = sum(bl(1:find(bl == longest_run & bv == 1, 1) - 1)) + 1
pieces = regexp(packed, '\d*[a-z]', 'match');
unpacked = '';
for k = 1:numel(pieces)
  piece = pieces{k};
  cnt = str2double(piece(1:end-1));
  if isnan(cnt), cnt = 1; end
  unpacked = [unpacked repmat(piece(end), 1, cnt)];
end
unpacked
strcmp(unpacked, 'aaabccdddd')
printf("done\n");
