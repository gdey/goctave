% Low-level objects: fill, patch, rectangle, line and text.
figure;
t = linspace(0, 2 * pi, 6);
fill(cos(t(1:5)), sin(t(1:5)), 'y');
hold on
patch([1.5 3 2.25], [-1 -1 0.6], [0.3 0.6 0.9], 'EdgeColor', 'none', 'FaceAlpha', 0.7);
rectangle('Position', [-3 -1 1.2 2], 'FaceColor', [0.9 0.5 0.5]);
rectangle('Position', [-3 1.4 2 1], 'Curvature', [0.4 0.8], 'LineWidth', 2);
rectangle('Position', [1.5 1.2 1.5 1.5], 'Curvature', [1 1], 'FaceColor', 'g', 'EdgeColor', 'k');
line([-3 3], [-1.5 -1.5], 'Color', 'k', 'LineStyle', '--');
text(0, 0, 'pentagon', 'HorizontalAlignment', 'center');
text(2.25, -0.6, 'patch', 'HorizontalAlignment', 'center', 'Color', 'w', 'FontWeight', 'bold');
text(-2.4, 0, 'rectangle', 'Rotation', 90, 'HorizontalAlignment', 'center');
text(2.25, 1.95, 'ellipse', 'HorizontalAlignment', 'center', 'FontSize', 8);
hold off
axis equal
axis([-3.5 3.5 -2 3]);
box off
title('fill, patch, rectangle, line, text');
