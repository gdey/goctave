% 2-D array processing in the style of image code.
img = zeros(64, 64);
[xx, yy] = meshgrid(1:64, 1:64);
img((xx - 32).^2 + (yy - 32).^2 < 15^2) = 1;
kernel = ones(3) / 9;
blurred = conv2(img, kernel, 'same');
gx = [-1 0 1; -2 0 2; -1 0 1];
gy = gx';
edges = sqrt(conv2(blurred, gx, 'same').^2 + conv2(blurred, gy, 'same').^2);
mask = edges > 0.5 * max(edges(:));
[r, c] = find(mask);
bbox = [min(r), min(c); max(r), max(c)];
crop = img(bbox(1,1):bbox(2,1), bbox(1,2):bbox(2,2));
flipped = crop(end:-1:1, :);
rot = flipped.';
padded = zeros(size(rot) + 2);
padded(2:end-1, 2:end-1) = rot;
hist_counts = histc(blurred(:), 0:0.1:1)';
scaled = uint8(255 * (blurred - min(blurred(:))) / (max(blurred(:)) - min(blurred(:))));
rgb = cat(3, scaled, scaled / 2, 255 - scaled);
thumb = rgb(1:4:end, 1:4:end, :);
imagesc(blurred); colormap(gray(256)); axis image off
colorbar
