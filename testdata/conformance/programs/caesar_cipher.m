1;
% Caesar and Vigenere ciphers with character arithmetic
function out = caesar(s, shift)
  out = s;
  up = s >= 'A' & s <= 'Z';
  lo = s >= 'a' & s <= 'z';
  out(up) = char(mod(s(up) - 'A' + shift, 26) + 'A');
  out(lo) = char(mod(s(lo) - 'a' + shift, 26) + 'a');
end
function out = vigenere(s, key, dir)
  out = s;
  j = 0;
  for k = 1:length(s)
    if s(k) >= 'A' && s(k) <= 'Z'
      shift = key(mod(j, length(key)) + 1) - 'A';
      out(k) = char(mod(s(k) - 'A' + dir * shift, 26) + 'A');
      j++;
    end
  end
end
msg = "Hello, World!";
enc = caesar(msg, 3);
disp(enc);
disp(caesar(enc, -3));
disp(caesar(msg, 13));
printf("%d\n", strcmp(caesar(caesar(msg, 13), 13), msg));
v = vigenere("ATTACK AT DAWN", "LEMON", 1);
disp(v);
disp(vigenere(v, "LEMON", -1));
freq = zeros(1, 26);
for ch = lower("the quick brown fox jumps over the lazy dog")
  if ch >= 'a' && ch <= 'z'
    freq(ch - 'a' + 1) += 1;
  end
end
[mx, i] = max(freq);
printf("%s %d %d\n", char('a' + i - 1), mx, all(freq > 0));
