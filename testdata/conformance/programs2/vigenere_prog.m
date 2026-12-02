% Caesar and Vigenere ciphers on upper-case text
1;
function out = caesar(txt, shift)
  out = txt;
  up = txt >= 'A' & txt <= 'Z';
  lo = txt >= 'a' & txt <= 'z';
  out(up) = char(mod(txt(up) - 'A' + shift, 26) + 'A');
  out(lo) = char(mod(txt(lo) - 'a' + shift, 26) + 'a');
end
function out = vigenere(txt, key, direction)
  out = txt;
  k = 0;
  for n = 1:numel(txt)
    ch = txt(n);
    if ch >= 'A' && ch <= 'Z'
      shift = key(mod(k, numel(key)) + 1) - 'A';
      out(n) = char(mod(ch - 'A' + direction * shift, 26) + 'A');
      k++;
    end
  end
end
plain = 'Hello, World!';
enc = caesar(plain, 3)
dec = caesar(enc, -3)
rot13 = caesar(plain, 13)
twice = caesar(rot13, 13)
strcmp(twice, plain)
class(enc)
msg = 'ATTACK AT DAWN';
ct = vigenere(msg, 'LEMON', 1)
pt = vigenere(ct, 'LEMON', -1)
isequal(pt, msg)
shifts = double('LEMON') - 65
for s = [1 5 25 26 27 -1]
  printf("%3d: %s\n", s, caesar('abcxyz', s));
end
target = caesar('the secret', 7);
for s = 0:25
  guess = caesar(target, -s);
  if !isempty(strfind(guess, 'the'))
    printf("shift %d gives '%s'\n", s, guess);
  end
end
freq = histc(double(upper('etaoin shrdlu eee ttt')), 65:90);
[~, top] = max(freq);
most_common = char(top + 64)
alphabet = char(65:90);
key_alpha = alphabet([4:26 1:3])
subst = msg;
mask = isletter(msg);
subst(mask) = key_alpha(msg(mask) - 64)
printf("done\n");
