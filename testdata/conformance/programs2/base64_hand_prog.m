% base64 encoding and decoding by hand with bit operations
1;
function out = b64_encode(txt)
  alphabet = ['A':'Z', 'a':'z', '0':'9', '+/'];
  bytes = double(txt);
  pad = mod(3 - mod(numel(bytes), 3), 3);
  bytes = [bytes zeros(1, pad)];
  out = '';
  for k = 1:3:numel(bytes)
    n = bitshift(bytes(k), 16) + bitshift(bytes(k+1), 8) + bytes(k+2);
    idx = [bitshift(n, -18), bitand(bitshift(n, -12), 63), bitand(bitshift(n, -6), 63), bitand(n, 63)];
    out = [out alphabet(idx + 1)];
  end
  if pad > 0
    out(end-pad+1:end) = '=';
  end
end
function txt = b64_decode(enc)
  alphabet = ['A':'Z', 'a':'z', '0':'9', '+/'];
  lookup = zeros(1, 128);
  lookup(double(alphabet)) = 0:63;
  pad = sum(enc == '=');
  enc(enc == '=') = 'A';
  vals = lookup(double(enc));
  bytes = [];
  for k = 1:4:numel(vals)
    n = bitshift(vals(k), 18) + bitshift(vals(k+1), 12) + bitshift(vals(k+2), 6) + vals(k+3);
    bytes = [bytes, bitand(bitshift(n, -16), 255), bitand(bitshift(n, -8), 255), bitand(n, 255)];
  end
  txt = char(bytes(1:end-pad));
end
samples = {'f', 'fo', 'foo', 'foob', 'fooba', 'foobar', 'Hello, World!'};
for k = 1:numel(samples)
  e = b64_encode(samples{k});
  d = b64_decode(e);
  printf("[%s] -> [%s] -> [%s] %d\n", samples{k}, e, d, strcmp(d, samples{k}));
end
e = b64_encode('Man')
d = b64_decode('TWFu')
size(b64_encode(''))
isempty(b64_decode(''))
lengths = cellfun(@(s) numel(b64_encode(s)), samples)
hex = sprintf('%02X', double('Hi!'))
bits = dec2bin(double('Hi!'), 8)
bitstr = reshape(bits', 1, [])
sextets = bin2dec(reshape(bitstr, 6, [])')'
checksum = mod(sum(double('Hello, World!')), 256)
x = bitxor(double('secret'), 42);
xored_back = char(bitxor(x, 42))
parity = mod(sum(dec2bin(double('A')) == '1'), 2)
printf("done\n");
