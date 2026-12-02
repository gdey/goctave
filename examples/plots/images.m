% Images, colormaps and contour lines.
x = linspace(-3, 3, 61);
y = linspace(-2, 2, 41);
[X, Y] = meshgrid(x, y);
Z = exp(-(X - 1).^2 - Y.^2) - 0.8 * exp(-(X + 1).^2 - (Y - 0.5).^2);

figure;
subplot(2, 2, 1);
imagesc(x, y, Z);
axis xy
colormap(gca, jet(32));
colorbar;
title('imagesc with jet(32)');

subplot(2, 2, 2);
contour(x, y, Z, 12);
grid on
title('contour, 12 levels');

subplot(2, 2, 3);
imshow((Z - min(Z(:))) / (max(Z(:)) - min(Z(:))));
title('imshow, grey scale');

subplot(2, 2, 4);
rgb = zeros(20, 30, 3);
rgb(:, :, 1) = repmat(linspace(0, 1, 30), 20, 1);
rgb(:, :, 2) = repmat(linspace(0, 1, 20)', 1, 30);
rgb(:, :, 3) = 0.4;
image(rgb);
title('true-colour image');
